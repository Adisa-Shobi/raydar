/// Coverage statuses returned by GET /templates/submissions/coverage.
/// Kept as plain strings (resilient to new server-side values).
const coverageStatusLive = 'live';
const coverageStatusInReview = 'in_review';

/// A transaction type already claimed for a bank, and by what.
class TakenType {
  const TakenType({required this.type, required this.status});

  /// One of "debit", "credit", "reversal".
  final String type;

  /// "live" (published template) or "in_review" (someone's submission).
  final String status;

  factory TakenType.fromJson(Map<String, dynamic> json) {
    return TakenType(
      type: json['type'] as String? ?? '',
      status: json['status'] as String? ?? '',
    );
  }
}

/// A bank the platform already knows about — from a published template or an
/// in-review submission. Drives create-step suggestions and type gating.
class BankCoverage {
  const BankCoverage({
    required this.bankName,
    this.logoUrl,
    this.taken = const [],
  });

  final String bankName;
  final String? logoUrl;
  final List<TakenType> taken;

  /// type → status, for O(1) chip gating lookups.
  Map<String, String> get takenTypes => {
    for (final t in taken)
      if (t.type.isNotEmpty) t.type: t.status,
  };

  factory BankCoverage.fromJson(Map<String, dynamic> json) {
    final rawTaken = json['taken'] as List<dynamic>?;
    return BankCoverage(
      bankName: json['bank_name'] as String? ?? '',
      logoUrl: json['logo_url'] as String?,
      taken:
          rawTaken
              ?.whereType<Map<String, dynamic>>()
              .map(TakenType.fromJson)
              .toList() ??
          const [],
    );
  }
}
