import 'package:purchases_flutter/purchases_flutter.dart';
import 'package:raydar_mobile/features/plus/widgets/plus_feature_list.dart';

/// Lifecycle of the paywall sheet. Confirmation states (activating → success /
/// timeout, plus pending) live in the same sheet the purchase happened in.
///
///   loading ─▶ loaded ──(subscribe)─▶ purchasing ─▶ activating ─▶ success
///                  │                       │            └─(cap)──▶ timeout
///                  │                       ├─(cancelled)──────────▶ loaded
///                  │                       ├─(pending approval)───▶ pending
///                  │                       └─(error)──────────────▶ failed
///   loading ─(no current offering / store error)─▶ noOfferings
enum PlusPaywallStatus {
  loading,
  loaded,
  noOfferings,
  purchasing,
  failed,
  activating,
  pending,
  success,
  timeout,
}

enum PlusPlan { annual, monthly }

enum PlusFailureKind { generic, alreadyPurchased }

class PlusPaywallState {
  const PlusPaywallState({
    this.status = PlusPaywallStatus.loading,
    this.plan = PlusPlan.annual,
    this.monthlyPackage,
    this.annualPackage,
    this.savingsPercent,
    this.trialEligibility = const {},
    this.contextLine,
    this.failureKind = PlusFailureKind.generic,
    this.expiryDateLabel,
    this.successInTrial = false,
    this.notice,
    this.visibleFeatures = const [],
  });

  final PlusPaywallStatus status;
  final PlusPlan plan;
  final Package? monthlyPackage;
  final Package? annualPackage;

  /// Feature rows whose flag is enabled — what the "What's included" list shows.
  final List<PlusFeature> visibleFeatures;

  /// Annual saving vs 12× monthly, computed at runtime. Null hides the badge.
  final int? savingsPercent;

  /// Per-product intro-offer eligibility, keyed by store product identifier —
  /// monthly/annual can differ. See [selectedTrialEligible].
  final Map<String, bool> trialEligibility;

  /// Optional reason the paywall was opened (from a conversion trigger).
  final String? contextLine;
  final PlusFailureKind failureKind;

  /// Formatted subscription expiry/renewal date for the success recap (e.g.
  /// "Jun 18, 2026"). Interpreted as the trial-end date when [successInTrial],
  /// otherwise the renewal date.
  final String? expiryDateLabel;

  /// Whether the confirmed purchase is in its free trial — drives whether the
  /// success copy says "free until / after trial" (server truth, never assumed).
  final bool successInTrial;

  /// One-shot transient message (e.g. "Nothing to restore"), rendered inline in
  /// the sheet. Cleared on the next emit (see [copyWith]) so it shows once.
  final String? notice;

  Package? get selectedPackage =>
      plan == PlusPlan.annual ? annualPackage : monthlyPackage;

  /// Whether the *selected* plan may show free-trial copy. Unknown product
  /// defaults to true so copy never hides spuriously.
  bool get selectedTrialEligible {
    final id = selectedPackage?.storeProduct.identifier;
    if (id == null) return true;
    return trialEligibility[id] ?? true;
  }

  bool get isPurchasing => status == PlusPaywallStatus.purchasing;

  /// Whether the sheet may be dismissed by swipe / barrier in this state.
  bool get isDismissible =>
      status == PlusPaywallStatus.loaded ||
      status == PlusPaywallStatus.noOfferings ||
      status == PlusPaywallStatus.failed ||
      status == PlusPaywallStatus.pending ||
      status == PlusPaywallStatus.loading;

  PlusPaywallState copyWith({
    PlusPaywallStatus? status,
    PlusPlan? plan,
    Package? monthlyPackage,
    Package? annualPackage,
    int? savingsPercent,
    Map<String, bool>? trialEligibility,
    String? contextLine,
    PlusFailureKind? failureKind,
    String? expiryDateLabel,
    bool? successInTrial,
    String? notice,
    List<PlusFeature>? visibleFeatures,
  }) {
    return PlusPaywallState(
      status: status ?? this.status,
      plan: plan ?? this.plan,
      monthlyPackage: monthlyPackage ?? this.monthlyPackage,
      annualPackage: annualPackage ?? this.annualPackage,
      savingsPercent: savingsPercent ?? this.savingsPercent,
      trialEligibility: trialEligibility ?? this.trialEligibility,
      contextLine: contextLine ?? this.contextLine,
      failureKind: failureKind ?? this.failureKind,
      expiryDateLabel: expiryDateLabel ?? this.expiryDateLabel,
      successInTrial: successInTrial ?? this.successInTrial,
      visibleFeatures: visibleFeatures ?? this.visibleFeatures,
      // Transient: not ?? — every emit clears it unless explicitly set.
      notice: notice,
    );
  }
}
