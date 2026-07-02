import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/data/template_submission_repository.dart';

/// Drives the forward-token "submit a new bank" flow end to end:
/// gate → opt-in → create → forward instructions → waiting (poll) → preview →
/// confirm. Owns the foreground poll timer and tears it down in [close].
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
       super(const SubmitBankState());

  final TemplateSubmissionRepository _repository;
  final OnboardingRepository _onboarding;
  final AppEventBus _appEventBus;

  /// How often the waiting screen re-checks the submission while open.
  final Duration pollInterval;

  /// Cap on foreground polling before we stop and tell the user to come back.
  final Duration maxPollDuration;

  Timer? _pollTimer;
  Duration _elapsed = Duration.zero;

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
  }

  /// Form back-arrow → opt-in explainer (form fields are retained).
  void backToOptIn() {
    emit(state.copyWith(status: SubmitBankStatus.optIn));
  }

  void updateBankName(String value) {
    emit(state.copyWith(bankName: value));
  }

  void selectTransactionType(String type) {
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
    if (state.submission == null) return;
    emit(state.copyWith(status: SubmitBankStatus.waiting, pollTimedOut: false));
    _startPolling();
  }

  void _startPolling() {
    _pollTimer?.cancel();
    _elapsed = Duration.zero;
    _pollTimer = Timer.periodic(pollInterval, (_) => _poll());
  }

  void _stopPolling() {
    _pollTimer?.cancel();
    _pollTimer = null;
  }

  Future<void> _poll() async {
    final submission = state.submission;
    if (submission == null) {
      _stopPolling();
      return;
    }

    _elapsed += pollInterval;
    if (_elapsed >= maxPollDuration) {
      _stopPolling();
      if (!isClosed) emit(state.copyWith(pollTimedOut: true));
      return;
    }

    try {
      final updated = await _repository.getSubmission(submission.id);
      if (isClosed) return;
      _applyPolledSubmission(updated);
    } on ApiException catch (e) {
      // Transient errors keep polling; log and wait for the next tick.
      AppLogger.warning('submission poll failed: ${e.message}');
    }
  }

  void _applyPolledSubmission(TemplateSubmission updated) {
    switch (updated.status) {
      case SubmissionStatus.redactedPreview:
        _stopPolling();
        emit(
          state.copyWith(
            status: SubmitBankStatus.reviewingPreview,
            submission: updated,
          ),
        );
        _notifyUpdated();
      case SubmissionStatus.rejected:
        _stopPolling();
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
          _stopPolling();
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
        _stopPolling();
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
    _stopPolling();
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
      if (emitStatus) {
        // Keep the user on their current step — the submission is still live.
        emit(
          state.copyWith(
            errorMessage: 'Could not cancel submission: ${e.message}',
            isDiscarding: false,
          ),
        );
      }
      // Restore polling so the waiting screen stays functional.
      if (state.status == SubmitBankStatus.waiting) _startPolling();
    }
  }

  /// Discard the expired intent and return to the form to retry.
  Future<void> startOver() async {
    await discard(emitStatus: false);
    if (isClosed) return;
    emit(
      SubmitBankState(
        status: SubmitBankStatus.create,
        forwardEmail: state.forwardEmail,
        bankName: state.bankName,
        transactionType: state.transactionType,
      ),
    );
  }

  void _notifyUpdated() =>
      _appEventBus.emit(const TemplateSubmissionUpdatedEvent());

  @override
  Future<void> close() {
    _stopPolling();
    return super.close();
  }
}
