import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/senders/cubit/discover_senders_state.dart';
import 'package:raydar_mobile/features/senders/data/discovery_cache_store.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

/// Cooldown applied when a 429 doesn't carry a `Retry-After` header — mirrors
/// the backend's discovery rate-limit window.
const _defaultRateLimitCooldown = Duration(minutes: 15);

enum _JobPhase { none, discovery, scan }

/// Drives sender discovery for both onboarding (auto-runs once, no cache) and
/// the settings entry point (cache-first, explicit rescan, rate-limit aware).
class DiscoverSendersCubit extends Cubit<DiscoverSendersState> {
  DiscoverSendersCubit({
    required SenderRepository senderRepository,
    required JobRepository jobRepository,
    required JobPoller jobPoller,
    required DiscoveryCacheStore cacheStore,
    this.autoDiscover = false,
    this.triggerScanOnSuccess = false,
  }) : _senderRepo = senderRepository,
       _jobRepo = jobRepository,
       _jobPoller = jobPoller,
       _cacheStore = cacheStore,
       super(_initialState(cacheStore, autoDiscover)) {
    _jobPoller.statusStream.listen(_onJobStatus, onError: _onJobError);
    unawaited(_filterAgainstConfiguredSenders());
    if (autoDiscover) unawaited(discover());
  }

  final SenderRepository _senderRepo;
  final JobRepository _jobRepo;
  final JobPoller _jobPoller;
  final DiscoveryCacheStore _cacheStore;
  final bool autoDiscover;
  final bool triggerScanOnSuccess;

  _JobPhase _phase = _JobPhase.none;

  static DiscoverSendersState _initialState(
    DiscoveryCacheStore cacheStore,
    bool autoDiscover,
  ) {
    final cached = cacheStore.getCandidates();
    final retryAfterUntil = cacheStore.getRetryAfterUntil();
    final isRateLimited =
        retryAfterUntil != null && retryAfterUntil.isAfter(DateTime.now());
    return DiscoverSendersState(
      status: autoDiscover
          ? DiscoverSendersStatus.discovering
          : (isRateLimited
                ? DiscoverSendersStatus.rateLimited
                : DiscoverSendersStatus.idle),
      candidates: cached,
      selectedEmails: cached
          .where((c) => c.isCovered)
          .map((c) => c.email)
          .toSet(),
      lastDiscoveredAt: cacheStore.getDiscoveredAt(),
      retryAfterUntil: retryAfterUntil,
    );
  }

  /// Drops candidates the user has already configured as senders, so a
  /// settings re-entry never re-offers a bank that's already tracked.
  /// Best-effort: a network failure here just leaves the cache unfiltered.
  Future<void> _filterAgainstConfiguredSenders() async {
    if (state.candidates.isEmpty) return;
    try {
      final senders = await _senderRepo.fetchSenders();
      if (isClosed) return;
      final configured = senders
          .map((s) => s.emailPattern.toLowerCase())
          .toSet();
      final filtered = state.candidates
          .where((c) => !configured.contains(c.email.toLowerCase()))
          .toList();
      if (filtered.length == state.candidates.length) return;
      emit(
        state.copyWith(
          candidates: filtered,
          selectedEmails: state.selectedEmails
              .where((e) => filtered.any((c) => c.email == e))
              .toSet(),
        ),
      );
    } catch (e) {
      AppLogger.warning('Failed to filter configured senders: $e');
    }
  }

  /// Kicks off a discovery scan. Pre-flight guarded against the cached
  /// cooldown so a request already known to be rate-limited is never sent.
  Future<void> discover() async {
    final until = state.retryAfterUntil;
    if (until != null && until.isAfter(DateTime.now())) {
      emit(state.copyWith(status: DiscoverSendersStatus.rateLimited));
      return;
    }

    emit(
      state.copyWith(
        status: DiscoverSendersStatus.discovering,
        discoveryProgress: 0,
      ),
    );
    _phase = _JobPhase.discovery;
    try {
      final jobId = await _jobRepo.startSenderDiscovery();
      if (isClosed) return;
      _jobPoller.start(jobId);
    } on ApiException catch (e) {
      if (isClosed) return;
      if (e.code == BackendErrorCode.rateLimited) {
        final retryAfterUntil = DateTime.now().add(
          e.retryAfter ?? _defaultRateLimitCooldown,
        );
        unawaited(_cacheStore.saveRetryAfterUntil(retryAfterUntil));
        emit(
          state.copyWith(
            status: DiscoverSendersStatus.rateLimited,
            retryAfterUntil: retryAfterUntil,
          ),
        );
        return;
      }
      // Broad-ish catch: any other failure to start must fall through to the
      // manual form, not leave the screen stuck on "discovering".
      AppLogger.warning('Sender discovery failed to start: $e');
      emit(state.copyWith(status: DiscoverSendersStatus.ready));
    } catch (e) {
      AppLogger.warning('Sender discovery failed to start: $e');
      if (isClosed) return;
      emit(state.copyWith(status: DiscoverSendersStatus.ready));
    }
  }

  void _onJobStatus(JobStatus status) {
    if (isClosed || _phase == _JobPhase.none) return;
    switch (_phase) {
      case _JobPhase.discovery:
        _onDiscoveryStatus(status);
      case _JobPhase.scan:
        _onScanStatus(status);
      case _JobPhase.none:
        break;
    }
  }

  void _onDiscoveryStatus(JobStatus status) {
    if (status.status == 'completed') {
      List<SenderCandidate> candidates;
      try {
        final raw = status.metadata['candidates'] as List<dynamic>? ?? [];
        candidates = raw
            .map((e) => SenderCandidate.fromJson(e as Map<String, dynamic>))
            .toList();
      } catch (e) {
        AppLogger.warning('Sender discovery returned malformed metadata: $e');
        emit(state.copyWith(status: DiscoverSendersStatus.ready));
        _phase = _JobPhase.none;
        return;
      }
      // Pre-tick template matches only — everything else starts unticked so
      // nobody has to untick newsletters.
      final preselected = candidates
          .where((c) => c.isCovered)
          .map((c) => c.email)
          .toSet();
      unawaited(_cacheStore.saveCandidates(candidates));
      emit(
        state.copyWith(
          status: DiscoverSendersStatus.ready,
          candidates: candidates,
          selectedEmails: preselected,
          discoveryProgress: 100,
          lastDiscoveredAt: DateTime.now(),
        ),
      );
      _phase = _JobPhase.none;
      unawaited(_filterAgainstConfiguredSenders());
    } else if (status.status == 'failed') {
      AppLogger.warning('Sender discovery job failed: ${status.error}');
      emit(state.copyWith(status: DiscoverSendersStatus.ready));
      _phase = _JobPhase.none;
    } else {
      emit(state.copyWith(discoveryProgress: status.progress));
    }
  }

  void _onScanStatus(JobStatus status) {
    if (status.status == 'completed' || status.status == 'failed') {
      // A scan failure post-add is silent by design (mirrors the pre-existing
      // template-import scan behaviour) — the banks are already saved, and
      // the scan will pick them up on the next run regardless.
      emit(state.copyWith(status: DiscoverSendersStatus.done));
      _phase = _JobPhase.none;
    }
  }

  void _onJobError(Object e) {
    if (isClosed || _phase == _JobPhase.none) return;
    AppLogger.warning('Job polling failed: $e');
    if (_phase == _JobPhase.discovery) {
      emit(state.copyWith(status: DiscoverSendersStatus.ready));
    } else {
      emit(state.copyWith(status: DiscoverSendersStatus.done));
    }
    _phase = _JobPhase.none;
  }

  void toggleCandidate(String email) {
    final updated = Set<String>.from(state.selectedEmails);
    if (updated.contains(email)) {
      updated.remove(email);
    } else {
      updated.add(email);
    }
    emit(state.copyWith(selectedEmails: updated));
  }

  /// Returns false if [emailPattern] is already selected (no-op).
  bool addManualSender(String providerName, String emailPattern) {
    final entry = CustomSenderEntry(
      providerName: providerName,
      emailPattern: emailPattern.toLowerCase(),
    );
    // Case-insensitive, matching proceed()'s authoritative dedupe.
    final isDuplicate =
        state.manualSenders.any((e) => e.emailPattern == entry.emailPattern) ||
        state.candidates.any(
          (c) =>
              c.email.toLowerCase() == entry.emailPattern &&
              state.selectedEmails.contains(c.email),
        );
    if (isDuplicate) return false;
    emit(state.copyWith(manualSenders: [...state.manualSenders, entry]));
    return true;
  }

  void removeManualSender(int index) {
    final updated = List<CustomSenderEntry>.of(state.manualSenders)
      ..removeAt(index);
    emit(state.copyWith(manualSenders: updated));
  }

  Future<void> proceed() async {
    emit(
      state.copyWith(
        status: DiscoverSendersStatus.submitting,
        errorMessage: null,
      ),
    );

    final selected = state.candidates.where(
      (c) => state.selectedEmails.contains(c.email),
    );
    final templateIds = [
      for (final c in selected)
        if (c.templateId != null) c.templateId!,
    ];
    final covered = selected.where((c) => c.templateId != null);
    final uncovered = selected.where((c) => c.templateId == null);

    final addedSenderIds = <String>[];
    try {
      if (templateIds.isNotEmpty) {
        final imported = await _senderRepo.importFromTemplates(
          templateIds: templateIds,
          emailProvider: SenderRepository.defaultEmailProvider,
        );
        addedSenderIds.addAll(imported.map((s) => s.id));
      }

      final manualCandidates = [
        for (final c in uncovered)
          (
            providerName: c.displayName,
            emailProvider: SenderRepository.defaultEmailProvider,
            emailPattern: c.email,
          ),
        for (final e in state.manualSenders)
          (
            providerName: e.providerName,
            emailProvider: SenderRepository.defaultEmailProvider,
            emailPattern: e.emailPattern,
          ),
      ];
      // Seed with covered emails so bulkCreate never re-sends an address
      // already imported via importFromTemplates.
      final seenEmails = covered.map((c) => c.email.toLowerCase()).toSet();
      final manual = [
        for (final m in manualCandidates)
          if (seenEmails.add(m.emailPattern.toLowerCase())) m,
      ];
      if (manual.isNotEmpty) {
        final created = await _senderRepo.bulkCreate(senders: manual);
        addedSenderIds.addAll(created.map((s) => s.id));
      }
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: DiscoverSendersStatus.failure,
          errorMessage: addedSenderIds.isEmpty
              ? e.message
              : 'Some banks were added, but not all. Try again.',
        ),
      );
      return;
    } catch (e) {
      // Broad catch, same reasoning as discover().
      AppLogger.warning('Sender submission failed: $e');
      if (isClosed) return;
      emit(
        state.copyWith(
          status: DiscoverSendersStatus.failure,
          errorMessage: addedSenderIds.isEmpty
              ? 'Something went wrong. Please try again.'
              : 'Some banks were added, but not all. Try again.',
        ),
      );
      return;
    }

    if (!triggerScanOnSuccess || addedSenderIds.isEmpty) {
      if (isClosed) return;
      emit(state.copyWith(status: DiscoverSendersStatus.done));
      return;
    }

    emit(state.copyWith(status: DiscoverSendersStatus.scanning));
    _phase = _JobPhase.scan;
    try {
      final jobId = await _jobRepo.startScan(
        lookbackDays: JobRepository.onboardingLookbackDays,
        senderIds: addedSenderIds,
      );
      if (isClosed) return;
      _jobPoller.start(jobId);
    } on ApiException catch (e) {
      if (isClosed) return;
      _phase = _JobPhase.none;
      if (e.code == BackendErrorCode.conflict) {
        // A scan is already running — it'll pick up the new senders too.
        emit(state.copyWith(status: DiscoverSendersStatus.done));
        return;
      }
      if (e.code == BackendErrorCode.rateLimited) {
        // The one failure mode that must not be silent: the banks were
        // added, but nothing will scan for them until the user retries.
        emit(
          state.copyWith(
            status: DiscoverSendersStatus.scanFailed,
            errorMessage:
                "Your banks were added, but we couldn't scan for them yet. "
                'The inbox scan limit was reached. Try again shortly from '
                'Manage Banks.',
          ),
        );
        return;
      }
      emit(state.copyWith(status: DiscoverSendersStatus.done));
    } catch (e) {
      AppLogger.warning('Post-add scan failed to start: $e');
      if (isClosed) return;
      _phase = _JobPhase.none;
      emit(state.copyWith(status: DiscoverSendersStatus.done));
    }
  }

  void skip() {
    emit(state.copyWith(status: DiscoverSendersStatus.done));
  }

  @override
  Future<void> close() {
    _jobPoller.dispose();
    return super.close();
  }
}
