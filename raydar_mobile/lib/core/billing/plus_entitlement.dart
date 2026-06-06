/// Server-truth Plus status from `GET /billing/entitlements` — the only Plus
/// signal the app trusts, never the local RevenueCat SDK state.
class PlusEntitlement {
  const PlusEntitlement({
    required this.hasPlus,
    this.source = '',
    this.status = '',
    this.expiresAt,
    this.inTrial = false,
    this.willRenew = false,
    this.isFamilyShare = false,
    this.region = '',
    this.trialStartedAt,
    this.trialEndsAt,
  });

  final bool hasPlus;

  /// How Plus was granted: `paid`, `trial`, `credit`, or empty.
  final String source;

  /// Subscription status: `active`, `cancelled`, `in_grace_period`,
  /// `billing_issue`, `expired`, `refunded`, or empty.
  final String status;

  final DateTime? expiresAt;
  final bool inTrial;
  final bool willRenew;
  final bool isFamilyShare;

  /// Purchase region (e.g. `US`, `NG`), or empty.
  final String region;

  /// Bounds of the store free-trial window, set only while [inTrial]; the
  /// dashboard derives "days left" and the depleting ring from the span.
  final DateTime? trialStartedAt;
  final DateTime? trialEndsAt;

  factory PlusEntitlement.fromJson(Map<String, dynamic> json) {
    final rawExpires = json['expires_at'] as String?;
    final rawTrialStart = json['trial_started_at'] as String?;
    final rawTrialEnds = json['trial_ends_at'] as String?;
    return PlusEntitlement(
      hasPlus: json['has_plus'] as bool? ?? false,
      source: json['source'] as String? ?? '',
      status: json['status'] as String? ?? '',
      expiresAt: rawExpires == null ? null : DateTime.tryParse(rawExpires),
      inTrial: json['in_trial'] as bool? ?? false,
      willRenew: json['will_renew'] as bool? ?? false,
      isFamilyShare: json['is_family_share'] as bool? ?? false,
      region: json['region'] as String? ?? '',
      trialStartedAt: rawTrialStart == null
          ? null
          : DateTime.tryParse(rawTrialStart),
      trialEndsAt: rawTrialEnds == null
          ? null
          : DateTime.tryParse(rawTrialEnds),
    );
  }
}
