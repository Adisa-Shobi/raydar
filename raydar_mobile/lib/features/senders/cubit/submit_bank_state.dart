import 'package:raydar_mobile/core/models/models.dart';

const _sentinel = Object();

/// The transaction types a submission can declare. Single source of truth
/// for the chip row and for [SubmitBankState.allTypesTaken].
const submittableTxTypes = [
  (value: 'debit', label: 'Debit'),
  (value: 'credit', label: 'Credit'),
  (value: 'reversal', label: 'Reversal'),
];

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

/// One row in the create-step bank suggestion list. Either a known bank from
/// coverage (live/in-review types) or the user's own resumable draft.
class BankSuggestion {
  const BankSuggestion({
    required this.bankName,
    this.logoUrl,
    this.coverage,
    this.draft,
  });

  final String bankName;
  final String? logoUrl;

  /// Set when the bank has a live template or someone's in-review submission.
  final BankCoverage? coverage;

  /// Set when the row matches one of the user's own resumable submissions.
  final TemplateSubmission? draft;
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
    this.coverage = const [],
    this.mySubmissions = const [],
    this.suggestions = const [],
    this.selectedBank,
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

  /// Known banks (live templates + in-review submissions). Best-effort:
  /// empty when the fetch failed — the form degrades to plain free text.
  final List<BankCoverage> coverage;

  /// The user's own submissions, for "Draft — resume" suggestion rows.
  final List<TemplateSubmission> mySubmissions;

  /// Suggestions matching the current [bankName] query (capped, may be empty).
  final List<BankSuggestion> suggestions;

  /// Set when the user tapped a coverage suggestion; cleared when they edit
  /// the text again. Drives [takenTypes] chip gating.
  final BankCoverage? selectedBank;

  /// type → status ("live" | "in_review") for the selected bank.
  Map<String, String> get takenTypes => selectedBank?.takenTypes ?? const {};

  /// Every submittable transaction type is already claimed for the selected bank.
  bool get allTypesTaken =>
      submittableTxTypes.every((t) => takenTypes.containsKey(t.value));

  bool get isBusy =>
      status == SubmitBankStatus.creatingIntent ||
      status == SubmitBankStatus.confirming;

  bool get isFormValid => bankName.trim().isNotEmpty && transactionType != null;

  SubmitBankState copyWith({
    SubmitBankStatus? status,
    TemplateSubmission? submission,
    String? forwardEmail,
    String? bankName,
    Object? transactionType = _sentinel,
    bool? pollTimedOut,
    String? errorMessage,
    String? errorCode,
    bool? isDiscarding,
    List<BankCoverage>? coverage,
    List<TemplateSubmission>? mySubmissions,
    List<BankSuggestion>? suggestions,
    Object? selectedBank = _sentinel,
  }) {
    return SubmitBankState(
      status: status ?? this.status,
      submission: submission ?? this.submission,
      forwardEmail: forwardEmail ?? this.forwardEmail,
      bankName: bankName ?? this.bankName,
      transactionType: transactionType == _sentinel
          ? this.transactionType
          : transactionType as String?,
      pollTimedOut: pollTimedOut ?? this.pollTimedOut,
      errorMessage: errorMessage,
      errorCode: errorCode,
      isDiscarding: isDiscarding ?? this.isDiscarding,
      coverage: coverage ?? this.coverage,
      mySubmissions: mySubmissions ?? this.mySubmissions,
      suggestions: suggestions ?? this.suggestions,
      selectedBank: selectedBank == _sentinel
          ? this.selectedBank
          : selectedBank as BankCoverage?,
    );
  }
}
