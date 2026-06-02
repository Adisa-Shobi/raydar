import 'package:raydar_mobile/core/models/models.dart';

/// Steps of the submit-a-bank flow. The cubit drives the whole lifecycle so
/// the single screen can swap its body by status.
///
///   checkingConnection ─▶ needsEmailConnection   (no mailbox connected)
///                      └▶ optIn ─▶ create ─▶ creatingIntent ─▶ awaitingForward
///   awaitingForward ─(I've forwarded)────────────▶ waiting
///   waiting ─(poll sees redacted_preview)────────▶ reviewingPreview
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
  confirming,
  confirmed,
  expired,
  failure,
}

class SubmitBankState {
  const SubmitBankState({
    this.status = SubmitBankStatus.checkingConnection,
    this.submission,
    this.forwardEmail,
    this.bankName = '',
    this.selectedCountry,
    this.countries = const [],
    this.pollTimedOut = false,
    this.errorMessage,
    this.errorCode,
  });

  final SubmitBankStatus status;
  final TemplateSubmission? submission;

  /// The connected mailbox address (from the OAuth connection) — the address
  /// the user forwards the sample to, since that's the inbox we scan. Note
  /// this is NOT necessarily the login email.
  final String? forwardEmail;

  /// Opt-in form fields.
  final String bankName;
  final String? selectedCountry;

  /// Selectable countries (ISO 3166-1 alpha-2), from the offline catalog.
  final List<Country> countries;

  /// Set when polling has run past its cap without the forward arriving.
  final bool pollTimedOut;
  final String? errorMessage;

  /// Backend error code (e.g. BANK_ALREADY_APPROVED, RATE_LIMITED) so the UI
  /// can special-case messaging.
  final String? errorCode;

  bool get isBusy =>
      status == SubmitBankStatus.creatingIntent ||
      status == SubmitBankStatus.confirming;

  bool get isFormValid => bankName.trim().isNotEmpty && selectedCountry != null;

  /// Display name for the currently selected country, if any.
  String? get selectedCountryName => countries
      .where((c) => c.code == selectedCountry)
      .map((c) => c.name)
      .firstOrNull;

  SubmitBankState copyWith({
    SubmitBankStatus? status,
    TemplateSubmission? submission,
    String? forwardEmail,
    String? bankName,
    String? selectedCountry,
    List<Country>? countries,
    bool? pollTimedOut,
    String? errorMessage,
    String? errorCode,
  }) {
    return SubmitBankState(
      status: status ?? this.status,
      submission: submission ?? this.submission,
      forwardEmail: forwardEmail ?? this.forwardEmail,
      bankName: bankName ?? this.bankName,
      selectedCountry: selectedCountry ?? this.selectedCountry,
      countries: countries ?? this.countries,
      pollTimedOut: pollTimedOut ?? this.pollTimedOut,
      errorMessage: errorMessage,
      errorCode: errorCode,
    );
  }
}
