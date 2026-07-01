import 'package:raydar_mobile/core/models/models.dart';

/// Steps of the submit-a-bank flow. The cubit drives the whole lifecycle so
/// the single screen can swap its body by status.
///
///   checkingConnection ─▶ needsEmailConnection   (no mailbox connected)
///                      └▶ optIn ─▶ create ─▶ creatingIntent ─▶ awaitingForward
///   awaitingForward ─(I've forwarded)────────────▶ waiting
///   waiting ─(poll sees redacted_preview)────────▶ reviewingPreview
///   waiting ─(backend rejects: already covered)──▶ alreadyCovered
///   waiting ─(token expired)─────────────────────▶ expired
///   reviewingPreview ─(confirm)──────────────────▶ confirming ─▶ confirmed
enum SubmitBankStatus {
  checkingConnection,
  needsEmailConnection,
  optIn,
  create,
  creatingIntent,
  awaitingForward,
  waiting,
  reviewingPreview,
  inReview,
  confirming,
  confirmed,
  expired,
  alreadyCovered,
  discarded,
  failure,
}

class SubmitBankState {
  const SubmitBankState({
    this.status = SubmitBankStatus.checkingConnection,
    this.submission,
    this.forwardEmail,
    this.bankName = '',
    this.transactionType,
    this.pollTimedOut = false,
    this.errorMessage,
    this.errorCode,
    this.isDiscarding = false,
  });

  final SubmitBankStatus status;
  final TemplateSubmission? submission;

  /// The connected mailbox address (from the OAuth connection) — the address
  /// the user forwards the sample to, since that's the inbox we scan. Note
  /// this is NOT necessarily the login email.
  final String? forwardEmail;

  /// Intent form fields.
  final String bankName;

  /// One of "debit", "credit", "reversal" — declared at intent time.
  final String? transactionType;

  /// Set when polling has run past its cap without the forward arriving.
  final bool pollTimedOut;
  final String? errorMessage;

  /// Backend error code (e.g. TEMPLATE_ALREADY_COVERED, RATE_LIMITED) so the
  /// UI can special-case messaging.
  final String? errorCode;
  final bool isDiscarding;

  bool get isBusy =>
      status == SubmitBankStatus.creatingIntent ||
      status == SubmitBankStatus.confirming;

  bool get isFormValid => bankName.trim().isNotEmpty && transactionType != null;

  SubmitBankState copyWith({
    SubmitBankStatus? status,
    TemplateSubmission? submission,
    String? forwardEmail,
    String? bankName,
    String? transactionType,
    bool? pollTimedOut,
    String? errorMessage,
    String? errorCode,
    bool? isDiscarding,
  }) {
    return SubmitBankState(
      status: status ?? this.status,
      submission: submission ?? this.submission,
      forwardEmail: forwardEmail ?? this.forwardEmail,
      bankName: bankName ?? this.bankName,
      transactionType: transactionType ?? this.transactionType,
      pollTimedOut: pollTimedOut ?? this.pollTimedOut,
      errorMessage: errorMessage,
      errorCode: errorCode,
      isDiscarding: isDiscarding ?? this.isDiscarding,
    );
  }
}
