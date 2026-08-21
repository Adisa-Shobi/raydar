import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

class OnboardingSendersCubit extends Cubit<OnboardingSendersState> {
  OnboardingSendersCubit({
    required SenderRepository senderRepository,
    required JobRepository jobRepository,
    required JobPoller jobPoller,
  }) : _senderRepo = senderRepository,
       _jobRepo = jobRepository,
       _jobPoller = jobPoller,
       super(const OnboardingSendersState()) {
    _jobPoller.statusStream.listen(_onJobStatus, onError: _onJobError);
    _startDiscovery();
  }

  final SenderRepository _senderRepo;
  final JobRepository _jobRepo;
  final JobPoller _jobPoller;

  Future<void> _startDiscovery() async {
    try {
      final jobId = await _jobRepo.startSenderDiscovery();
      if (isClosed) return;
      _jobPoller.start(jobId);
    } catch (e) {
      // Broad catch: any failure here must fall through to the manual form,
      // not leave the screen stuck on "discovering".
      AppLogger.warning('Sender discovery failed to start: $e');
      if (isClosed) return;
      emit(state.copyWith(status: OnboardingSendersStatus.ready));
    }
  }

  void _onJobStatus(JobStatus status) {
    if (isClosed) return;
    if (status.status == 'completed') {
      List<SenderCandidate> candidates;
      try {
        final raw = status.metadata['candidates'] as List<dynamic>? ?? [];
        candidates = raw
            .map((e) => SenderCandidate.fromJson(e as Map<String, dynamic>))
            .toList();
      } catch (e) {
        AppLogger.warning('Sender discovery returned malformed metadata: $e');
        emit(state.copyWith(status: OnboardingSendersStatus.ready));
        return;
      }
      // Pre-tick template matches only — everything else starts unticked so
      // nobody has to untick newsletters.
      final preselected = candidates
          .where((c) => c.isCovered)
          .map((c) => c.email)
          .toSet();
      emit(
        state.copyWith(
          status: OnboardingSendersStatus.ready,
          candidates: candidates,
          selectedEmails: preselected,
          discoveryProgress: 100,
        ),
      );
    } else if (status.status == 'failed') {
      AppLogger.warning('Sender discovery job failed: ${status.error}');
      emit(state.copyWith(status: OnboardingSendersStatus.ready));
    } else {
      emit(state.copyWith(discoveryProgress: status.progress));
    }
  }

  void _onJobError(Object e) {
    if (isClosed) return;
    AppLogger.warning('Sender discovery polling failed: $e');
    emit(state.copyWith(status: OnboardingSendersStatus.ready));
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

  void addManualSender(String providerName, String emailPattern) {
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
    if (isDuplicate) return;
    emit(state.copyWith(manualSenders: [...state.manualSenders, entry]));
  }

  void removeManualSender(int index) {
    final updated = List<CustomSenderEntry>.of(state.manualSenders)
      ..removeAt(index);
    emit(state.copyWith(manualSenders: updated));
  }

  Future<void> proceed() async {
    emit(
      state.copyWith(
        status: OnboardingSendersStatus.submitting,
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

    try {
      if (templateIds.isNotEmpty) {
        await _senderRepo.importFromTemplates(
          templateIds: templateIds,
          emailProvider: SenderRepository.defaultEmailProvider,
        );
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
        await _senderRepo.bulkCreate(senders: manual);
      }
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: OnboardingSendersStatus.failure,
          errorMessage: e.message,
        ),
      );
      return;
    } catch (e) {
      // Broad catch, same reasoning as _startDiscovery.
      AppLogger.warning('Sender onboarding submission failed: $e');
      if (isClosed) return;
      emit(
        state.copyWith(
          status: OnboardingSendersStatus.failure,
          errorMessage: 'Something went wrong. Please try again.',
        ),
      );
      return;
    }

    if (isClosed) return;
    emit(state.copyWith(status: OnboardingSendersStatus.done));
  }

  void skip() {
    emit(state.copyWith(status: OnboardingSendersStatus.done));
  }

  @override
  Future<void> close() {
    _jobPoller.dispose();
    return super.close();
  }
}
