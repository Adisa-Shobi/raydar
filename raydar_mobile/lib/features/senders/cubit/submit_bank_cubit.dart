import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/jobs/poller.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/data/template_submission_repository.dart';

/// Drives the forward-token "submit a new bank" flow end to end:
/// gate → opt-in → create → forward instructions → waiting (poll) → preview →
/// confirm. Owns the foreground poller and tears it down in [close].
class SubmitBankCubit extends Cubit<SubmitBankState> {
  SubmitBankCubit({
    required TemplateSubmissionRepository repository,
    required OnboardingRepository onboardingRepository,
    required AppEventBus appEventBus,
    this.pollInterval = const Duration(seconds: 12),
    this.maxPollDuration = const Duration(minutes: 5),
  }) : _repository = repository,
       _onboarding = onboardingRepository,
       _appEventBus = appEventBus,
       _poller = Poller<TemplateSubmission>(
         fetch: repository.getSubmission,
         pollInterval: pollInterval,
         maxPollDuration: maxPollDuration,
       ),
       super(const SubmitBankState()) {
    _poller.stream.listen(
      (updated) {
        if (isClosed) return;
        _applyPolledSubmission(updated);
      },
      onError: (Object e) {
        if (isClosed) return;
        emit(state.copyWith(pollTimedOut: true));
      },
    );
  }

  final TemplateSubmissionRepository _repository;
  final OnboardingRepository _onboarding;
  final AppEventBus _appEventBus;
  final Poller<TemplateSubmission> _poller;

  /// How often the waiting screen re-checks the submission while open.
  final Duration pollInterval;

  /// Cap on foreground polling before we stop and tell the user to come back.
  final Duration maxPollDuration;

  /// Gate the flow on a connected mailbox — the forward can't be ingested
  /// without one. Emits [needsEmailConnection] when nothing is connected.
  Future<void> checkConnection() async {
    emit(state.copyWith(status: SubmitBankStatus.checkingConnection));
    try {
      final connected = await _onboarding.checkConnectionStatus();
      if (isClosed) return;
      if (connected.isEmpty) {
        emit(state.copyWith(status: SubmitBankStatus.needsEmailConnection));
        return;
      }
      // Forward goes to the connected mailbox we scan, not the login email.
      emit(
        state.copyWith(
          status: SubmitBankStatus.optIn,
          forwardEmail: connected.first.email,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: SubmitBankStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  /// Resolve the connected mailbox address to forward to. Non-fatal on error.
  Future<void> _loadForwardEmail() async {
    try {
      final connected = await _onboarding.checkConnectionStatus();
      if (isClosed || connected.isEmpty) return;
      emit(state.copyWith(forwardEmail: connected.first.email));
    } on ApiException catch (e) {
      AppLogger.warning('could not load forward email: ${e.message}');
    }
  }

  /// Opt-in "Continue" → the bank/country form.
  void proceedToCreate() {
    emit(state.copyWith(status: SubmitBankStatus.create));
    _loadBankContext();
  }

  /// Form back-arrow → opt-in explainer (form fields are retained).
  void backToOptIn() {
    emit(state.copyWith(status: SubmitBankStatus.optIn));
  }

  bool _bankContextLoaded = false;

  /// Best-effort, once per cubit: fetch bank coverage (suggestions + type
  /// gating) and own submissions (draft-resume rows). Each failure degrades
  /// silently to plain free-text behavior — no error UI.
  Future<void> _loadBankContext() async {
    if (_bankContextLoaded) return;
    _bankContextLoaded = true;
    try {
      final coverage = await _repository.fetchCoverage();
      if (isClosed) return;
      // Re-pass errorMessage/errorCode: copyWith clears them by default, and
      // this async emit can land after a failure set them (e.g. createIntent).
      if (coverage.isNotEmpty) {
        emit(
          state.copyWith(
            coverage: coverage,
            errorMessage: state.errorMessage,
            errorCode: state.errorCode,
          ),
        );
      }
    } catch (e) {
      // Best-effort: any failure (API, parse, offline) degrades silently.
      AppLogger.warning('coverage load failed: $e');
    }
    try {
      final mine = await _repository.listMine();
      if (isClosed) return;
      if (mine.isNotEmpty) {
        emit(
          state.copyWith(
            mySubmissions: mine,
            errorMessage: state.errorMessage,
            errorCode: state.errorCode,
          ),
        );
      }
    } catch (e) {
      // Best-effort: any failure (API, parse, offline) degrades silently.
      AppLogger.warning('own submissions load failed: $e');
    }
    // Context can land after the user has already typed (slow network): refresh
    // suggestions for the current query so they don't sit empty until a keystroke.
    final query = state.bankName.trim().toLowerCase();
    if (!isClosed && query.isNotEmpty && state.selectedBank == null) {
      // Preserve error fields: copyWith clears them by default, and this async
      // emit can land after a failure set them (e.g. createIntent).
      emit(
        state.copyWith(
          suggestions: _suggestionsFor(query),
          errorMessage: state.errorMessage,
          errorCode: state.errorCode,
        ),
      );
    }
  }

  void updateBankName(String value) {
    final query = value.trim().toLowerCase();
    final selected = state.selectedBank;
    // A tap on a suggestion canonicalizes the field to the bank's exact name;
    // any other edit drops the selection (free-typing stays first-class).
    final keepSelection =
        selected != null &&
        value.trim().toLowerCase() == selected.bankName.trim().toLowerCase();
    emit(
      state.copyWith(
        bankName: value,
        selectedBank: keepSelection ? selected : null,
        suggestions: keepSelection || query.isEmpty
            ? const <BankSuggestion>[]
            : _suggestionsFor(query),
      ),
    );
  }

  /// Case-insensitive substring match over own resumable drafts (first) and
  /// known banks, deduped by name, capped at 5.
  List<BankSuggestion> _suggestionsFor(String query) {
    final out = <BankSuggestion>[];
    final seen = <String>{};
    for (final sub in state.mySubmissions) {
      if (!sub.isResumable) continue;
      final name = sub.bankName.trim();
      if (!name.toLowerCase().contains(query)) continue;
      if (seen.add(name.toLowerCase())) {
        out.add(BankSuggestion(bankName: name, draft: sub));
      }
    }
    for (final bank in state.coverage) {
      final name = bank.bankName.trim();
      if (name.isEmpty || !name.toLowerCase().contains(query)) continue;
      if (seen.add(name.toLowerCase())) {
        out.add(
          BankSuggestion(bankName: name, logoUrl: bank.logoUrl, coverage: bank),
        );
      }
    }
    return out.take(5).toList();
  }

  /// Suggestion tap: draft rows resume that submission; coverage rows
  /// canonicalize the bank name and gate its taken transaction types.
  void selectSuggestion(BankSuggestion suggestion) {
    final draft = suggestion.draft;
    if (draft != null) {
      resume(draft);
      return;
    }
    final taken = suggestion.coverage?.takenTypes ?? const <String, String>{};
    final current = state.transactionType;
    emit(
      state.copyWith(
        bankName: suggestion.bankName,
        selectedBank: suggestion.coverage,
        suggestions: const <BankSuggestion>[],
        // Drop a previously-picked type that this bank already has.
        transactionType: current != null && taken.containsKey(current)
            ? null
            : current,
      ),
    );
  }

  void selectTransactionType(String type) {
    if (state.takenTypes.containsKey(type)) return;
    emit(state.copyWith(transactionType: type));
  }

  /// Re-open an existing in-flight submission (from My Submissions) at the
  /// right step, without re-fetching — the list already carries the full
  /// object. Only meaningful for `awaiting_forward`/`redacted_preview`.
  void resume(TemplateSubmission submission) {
    if (submission.status == SubmissionStatus.redactedPreview) {
      emit(
        state.copyWith(
          status: SubmitBankStatus.reviewingPreview,
          submission: submission,
        ),
      );
    } else if (submission.status == SubmissionStatus.awaitingForward) {
      if (submission.isTokenExpired) {
        emit(
          state.copyWith(
            status: SubmitBankStatus.expired,
            submission: submission,
          ),
        );
      } else {
        // Re-show the code + instructions; polling waits for startWaiting().
        emit(
          state.copyWith(
            status: SubmitBankStatus.awaitingForward,
            submission: submission,
            pollTimedOut: false,
          ),
        );
        _loadForwardEmail();
      }
    } else if (submission.status == SubmissionStatus.pending) {
      emit(
        state.copyWith(
          status: SubmitBankStatus.inReview,
          submission: submission,
        ),
      );
    } else {
      // Terminal state — nothing to resume; fall back to the gate.
      checkConnection();
    }
  }

  /// Create the submission intent (and the forward token) from the form state.
  Future<void> createIntent() async {
    final txType = state.transactionType;
    if (!state.isFormValid || txType == null) return;
    emit(state.copyWith(status: SubmitBankStatus.creatingIntent));
    try {
      final submission = await _repository.createIntent(
        bankName: state.bankName.trim(),
        transactionType: txType,
      );
      if (isClosed) return;
      // Show the forward instructions. Polling only begins once the user taps
      // "I've forwarded the email" (startWaiting).
      emit(
        state.copyWith(
          status: SubmitBankStatus.awaitingForward,
          submission: submission,
          pollTimedOut: false,
        ),
      );
      _notifyUpdated();
    } on ApiException catch (e) {
      if (isClosed) return;
      // Stay on the form so the user can fix the bank name / type and retry.
      emit(
        state.copyWith(
          status: SubmitBankStatus.create,
          errorMessage: e.message,
          errorCode: e.code,
        ),
      );
    }
  }

  /// User confirmed they forwarded the email → start watching for it.
  void startWaiting() {
    final submission = state.submission;
    if (submission == null) return;
    emit(state.copyWith(status: SubmitBankStatus.waiting, pollTimedOut: false));
    _poller.start(submission.id);
  }

  void _applyPolledSubmission(TemplateSubmission updated) {
    switch (updated.status) {
      case SubmissionStatus.redactedPreview:
        _poller.stop();
        emit(
          state.copyWith(
            status: SubmitBankStatus.reviewingPreview,
            submission: updated,
          ),
        );
        _notifyUpdated();
      case SubmissionStatus.rejected:
        _poller.stop();
        final isAlreadyCovered =
            updated.rejectionReason?.startsWith(
              submissionRejectedAlreadyCovered,
            ) ==
            true;
        emit(
          state.copyWith(
            status: isAlreadyCovered
                ? SubmitBankStatus.alreadyCovered
                : SubmitBankStatus.failure,
            submission: updated,
            errorCode: isAlreadyCovered
                ? submissionRejectedAlreadyCovered
                : null,
          ),
        );
        _notifyUpdated();
      case SubmissionStatus.awaitingForward:
      case SubmissionStatus.unknown:
        if (updated.isTokenExpired) {
          _poller.stop();
          emit(
            state.copyWith(
              status: SubmitBankStatus.expired,
              submission: updated,
            ),
          );
          _notifyUpdated();
        }
      // Still awaiting: keep polling without re-emitting (avoids churn).
      case SubmissionStatus.pending:
      case SubmissionStatus.approved:
        _poller.stop();
        emit(
          state.copyWith(
            status: SubmitBankStatus.confirmed,
            submission: updated,
          ),
        );
        _notifyUpdated();
    }
  }

  /// Manual refresh from the waiting screen (pull-to-refresh / button).
  Future<void> refresh() async {
    final submission = state.submission;
    if (submission == null) return;
    try {
      final updated = await _repository.getSubmission(submission.id);
      if (isClosed) return;
      _applyPolledSubmission(updated);
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(state.copyWith(errorMessage: e.message));
    }
  }

  /// Confirm the redacted preview → moves the submission to `pending`.
  Future<void> confirm() async {
    final submission = state.submission;
    if (submission == null) return;
    emit(state.copyWith(status: SubmitBankStatus.confirming));
    try {
      final updated = await _repository.confirm(submission.id);
      if (isClosed) return;
      emit(
        state.copyWith(status: SubmitBankStatus.confirmed, submission: updated),
      );
      _notifyUpdated();
    } on ApiException catch (e) {
      if (isClosed) return;
      // Lost a race (already confirmed/changed): re-sync to the server's truth
      // and route to a real screen instead of stranding on the spinner.
      if (e.code == 'WRONG_STATE') {
        await _resyncAfterFailedConfirm();
        return;
      }
      emit(
        state.copyWith(
          status: SubmitBankStatus.reviewingPreview,
          errorMessage: e.message,
          errorCode: e.code,
        ),
      );
    }
  }

  /// After a WRONG_STATE confirm, fetch the current submission and land on the
  /// matching step. Every branch resolves to a non-loading status so we never
  /// strand on the `confirming` spinner — including when the re-sync fetch fails.
  Future<void> _resyncAfterFailedConfirm() async {
    final submission = state.submission;
    if (submission == null) return;
    try {
      final updated = await _repository.getSubmission(submission.id);
      if (isClosed) return;
      final status = switch (updated.status) {
        // Already confirmed by a prior/duplicate request — treat as done.
        SubmissionStatus.pending ||
        SubmissionStatus.approved => SubmitBankStatus.confirmed,
        SubmissionStatus.redactedPreview => SubmitBankStatus.reviewingPreview,
        _ =>
          updated.isTokenExpired
              ? SubmitBankStatus.expired
              : SubmitBankStatus.reviewingPreview,
      };
      emit(state.copyWith(status: status, submission: updated));
    } on ApiException catch (e) {
      if (isClosed) return;
      // Couldn't re-sync — fall back to the preview so the user isn't stranded.
      emit(
        state.copyWith(
          status: SubmitBankStatus.reviewingPreview,
          errorMessage: e.message,
        ),
      );
    }
  }

  /// Discard the in-flight submission (cancel / abandon).
  Future<void> discard({bool emitStatus = true}) async {
    _poller.stop();
    final submission = state.submission;
    if (submission == null) return;

    if (emitStatus) {
      emit(state.copyWith(isDiscarding: true));
    }

    try {
      await _repository.discard(submission.id);
      if (isClosed) return;
      if (emitStatus) {
        emit(
          state.copyWith(
            status: SubmitBankStatus.discarded,
            isDiscarding: false,
          ),
        );
      } else {
        emit(state.copyWith(isDiscarding: false));
      }
      _notifyUpdated();
    } on ApiException catch (e) {
      AppLogger.warning('discard failed: ${e.message}');
      if (isClosed) return;
      emit(
        state.copyWith(
          errorMessage: 'Could not cancel submission: ${e.message}',
          isDiscarding: false,
        ),
      );
      // Restore polling so the waiting screen stays functional.
      if (state.status == SubmitBankStatus.waiting) {
        _poller.start(submission.id);
      }
    }
  }

  /// Discard the expired intent and return to the form to retry.
  Future<void> startOver() async {
    await discard(emitStatus: false);
    if (isClosed) return;
    if (state.errorMessage != null) return;
    emit(
      SubmitBankState(
        status: SubmitBankStatus.create,
        forwardEmail: state.forwardEmail,
        bankName: state.bankName,
        transactionType: state.transactionType,
        coverage: state.coverage,
        mySubmissions: state.mySubmissions,
        selectedBank: state.selectedBank,
      ),
    );
  }

  void _notifyUpdated() =>
      _appEventBus.emit(const TemplateSubmissionUpdatedEvent());

  @override
  Future<void> close() {
    _poller.dispose();
    return super.close();
  }
}
