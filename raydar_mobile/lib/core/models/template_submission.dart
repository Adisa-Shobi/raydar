const _sentinel = Object();

/// Lifecycle of a bank template submission. Mirrors the backend status strings.
/// Unknown values map to [unknown] so a new server-side status never crashes
/// the client (per the resilient-string-mapping convention).
///
///   awaitingForward ─(user forwards email)─▶ redactedPreview
///   redactedPreview ─(user confirms)──────▶ pending
///   pending ────────(admin reviews)───────▶ approved | rejected
enum SubmissionStatus {
  awaitingForward('awaiting_forward'),
  redactedPreview('redacted_preview'),
  pending('pending'),
  approved('approved'),
  rejected('rejected'),
  unknown('unknown');

  const SubmissionStatus(this.apiValue);

  final String apiValue;

  static SubmissionStatus fromApi(String value) {
    return SubmissionStatus.values.firstWhere(
      (s) => s.apiValue == value,
      orElse: () => SubmissionStatus.unknown,
    );
  }
}

/// Prefix on rejection_reason for system-initiated dedup rejections.
const submissionRejectedAlreadyCovered = 'TEMPLATE_ALREADY_COVERED';

/// Server-side redaction summary for a sample email (per-rule counts).
class RedactionMetadata {
  const RedactionMetadata({this.counts = const {}});

  final Map<String, int> counts;

  /// Total number of redactions applied across all rules.
  int get totalRedactions => counts.values.fold(0, (sum, c) => sum + c);

  factory RedactionMetadata.fromJson(Map<String, dynamic> json) {
    final rawCounts = json['counts'];
    final counts = <String, int>{};
    if (rawCounts is Map) {
      rawCounts.forEach((key, value) {
        if (value is num) counts['$key'] = value.toInt();
      });
    }
    return RedactionMetadata(counts: counts);
  }
}

/// A single redacted sample email attached to a submission.
class TemplateSubmissionEmail {
  const TemplateSubmissionEmail({
    required this.id,
    required this.subject,
    required this.body,
    this.senderEmail,
    this.receivedAt,
    required this.redactionMetadata,
  });

  final String id;
  final String subject;

  /// Redacted body — personal info already stripped server-side.
  final String body;
  final String? senderEmail;
  final DateTime? receivedAt;
  final RedactionMetadata redactionMetadata;

  factory TemplateSubmissionEmail.fromJson(Map<String, dynamic> json) {
    final received = json['received_at'] as String?;
    final rawMeta = json['redaction_metadata'];
    return TemplateSubmissionEmail(
      id: json['id'] as String,
      subject: json['subject'] as String? ?? '',
      body: json['body'] as String? ?? '',
      senderEmail: json['sender_email'] as String?,
      receivedAt: received == null ? null : DateTime.parse(received),
      redactionMetadata: rawMeta is Map<String, dynamic>
          ? RedactionMetadata.fromJson(rawMeta)
          : const RedactionMetadata(),
    );
  }
}

/// A bank template submission (forward-token intake).
class TemplateSubmission {
  const TemplateSubmission({
    required this.id,
    required this.bankName,
    this.country,
    required this.transactionType,
    required this.status,
    required this.rawStatus,
    required this.token,
    required this.tokenExpiresAt,
    required this.submittedAt,
    this.reviewedAt,
    this.rejectionReason,
    this.sampleEmails = const [],
  });

  final String id;
  final String bankName;

  /// ISO 3166-1 alpha-2 country code (legacy; present on old rows only).
  final String? country;

  /// One of "debit", "credit", "reversal" — declared at intent time.
  final String transactionType;
  final SubmissionStatus status;

  /// Raw status string from the API — use for display so unknown future
  /// statuses still render something sensible.
  final String rawStatus;

  /// Forward token in displayed form, e.g. `RDR-AAAA-BBBB-CCCC`.
  final String token;
  final DateTime tokenExpiresAt;
  final DateTime submittedAt;
  final DateTime? reviewedAt;
  final String? rejectionReason;
  final List<TemplateSubmissionEmail> sampleEmails;

  bool get isTokenExpired => DateTime.now().isAfter(tokenExpiresAt);

  /// Whether the submission can be resumed from My Submissions (in-flight
  /// states only — terminal states are read-only).
  bool get isResumable =>
      status == SubmissionStatus.awaitingForward ||
      status == SubmissionStatus.redactedPreview;

  bool get isExpired =>
      status == SubmissionStatus.awaitingForward && isTokenExpired;

  /// User-facing copy for the rejection reason; null when no rejection.
  String? get displayRejectionReason {
    if (rejectionReason == null) return null;
    if (rejectionReason!.startsWith(submissionRejectedAlreadyCovered)) {
      return 'A template for this sender already exists.';
    }
    return rejectionReason;
  }

  /// The most recent redacted email, if one has been attached.
  TemplateSubmissionEmail? get latestEmail =>
      sampleEmails.isEmpty ? null : sampleEmails.last;

  factory TemplateSubmission.fromJson(Map<String, dynamic> json) {
    final rawStatus = json['status'] as String? ?? 'unknown';
    final reviewed = json['reviewed_at'] as String?;
    final rawEmails = json['sample_emails'] as List<dynamic>?;
    return TemplateSubmission(
      id: json['id'] as String,
      bankName: json['bank_name'] as String,
      country: json['country'] as String?,
      transactionType: json['transaction_type'] as String? ?? 'debit',
      status: SubmissionStatus.fromApi(rawStatus),
      rawStatus: rawStatus,
      token: json['submission_token'] as String? ?? '',
      tokenExpiresAt: DateTime.parse(json['token_expires_at'] as String),
      submittedAt: DateTime.parse(json['submitted_at'] as String),
      reviewedAt: reviewed == null ? null : DateTime.parse(reviewed),
      rejectionReason: json['rejection_reason'] as String?,
      sampleEmails:
          rawEmails
              ?.map(
                (e) =>
                    TemplateSubmissionEmail.fromJson(e as Map<String, dynamic>),
              )
              .toList() ??
          const [],
    );
  }

  TemplateSubmission copyWith({
    String? id,
    String? bankName,
    Object? country = _sentinel,
    String? transactionType,
    SubmissionStatus? status,
    String? rawStatus,
    String? token,
    DateTime? tokenExpiresAt,
    DateTime? submittedAt,
    Object? reviewedAt = _sentinel,
    Object? rejectionReason = _sentinel,
    List<TemplateSubmissionEmail>? sampleEmails,
  }) {
    return TemplateSubmission(
      id: id ?? this.id,
      bankName: bankName ?? this.bankName,
      country: country == _sentinel ? this.country : country as String?,
      transactionType: transactionType ?? this.transactionType,
      status: status ?? this.status,
      rawStatus: rawStatus ?? this.rawStatus,
      token: token ?? this.token,
      tokenExpiresAt: tokenExpiresAt ?? this.tokenExpiresAt,
      submittedAt: submittedAt ?? this.submittedAt,
      reviewedAt: reviewedAt == _sentinel
          ? this.reviewedAt
          : reviewedAt as DateTime?,
      rejectionReason: rejectionReason == _sentinel
          ? this.rejectionReason
          : rejectionReason as String?,
      sampleEmails: sampleEmails ?? this.sampleEmails,
    );
  }
}
