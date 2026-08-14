import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:purchases_flutter/purchases_flutter.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/core/utils/date_formatter.dart';
import 'package:raydar_mobile/features/plus/cubit/plus_paywall_state.dart';
import 'package:raydar_mobile/features/plus/widgets/plus_feature_list.dart';

/// Human label for a package's *free* introductory offer, read from
/// RevenueCat (never hardcoded): "14-day", "1-week", "1-month", etc. Returns
/// null when the package has no intro offer or the intro offer isn't free.
String? freeTrialLabel(Package? pkg) {
  final intro = pkg?.storeProduct.introductoryPrice;
  if (intro == null || intro.price != 0) return null;
  final unit = switch (intro.periodUnit) {
    PeriodUnit.day => 'day',
    PeriodUnit.week => 'week',
    PeriodUnit.month => 'month',
    PeriodUnit.year => 'year',
    PeriodUnit.unknown => 'day',
  };
  return '${intro.periodNumberOfUnits}-$unit';
}

/// Drives the paywall sheet. Offerings + prices come from RevenueCat; Plus is
/// confirmed against server truth ([BillingRepository]) via a bounded poll —
/// the local RC SDK state is never used to grant access.
class PlusPaywallCubit extends Cubit<PlusPaywallState> {
  PlusPaywallCubit({
    required BillingService billing,
    required BillingRepository repository,
    required FeatureFlagsService featureFlags,
    String? contextLine,
    Duration pollInterval = const Duration(seconds: 2),
    int pollAttempts = 10,
  }) : _billing = billing,
       _repository = repository,
       _featureFlags = featureFlags,
       _pollInterval = pollInterval,
       _pollAttempts = pollAttempts,
       super(PlusPaywallState(contextLine: contextLine));

  final BillingService _billing;
  final BillingRepository _repository;
  final FeatureFlagsService _featureFlags;

  // Bounded confirmation poll (~2s × 10 ≈ 20s) before the optimistic timeout.
  final Duration _pollInterval;
  final int _pollAttempts;

  Future<void> load() async {
    emit(state.copyWith(status: PlusPaywallStatus.loading));
    try {
      final current = await _billing.getCurrentOffering();
      final monthly = current?.monthly;
      final annual = current?.annual;
      if (monthly == null && annual == null) {
        emit(state.copyWith(status: PlusPaywallStatus.noOfferings));
        return;
      }
      final eligibility = await _trialEligibility([monthly, annual]);
      if (isClosed) return;
      emit(
        state.copyWith(
          status: PlusPaywallStatus.loaded,
          monthlyPackage: monthly,
          annualPackage: annual,
          savingsPercent: _savingsPercent(monthly, annual),
          trialEligibility: eligibility,
          visibleFeatures: _visibleFeatures(),
          plan: annual != null ? PlusPlan.annual : PlusPlan.monthly,
        ),
      );
    } on BillingException catch (e) {
      if (isClosed) return;
      AppLogger.warning('Paywall offerings load failed: ${e.code}');
      emit(state.copyWith(status: PlusPaywallStatus.noOfferings));
    }
  }

  void selectPlan(PlusPlan plan) {
    // Selectable while idle (loaded) or after a recoverable failure; only the
    // in-flight purchase blocks switching plans.
    if (state.status != PlusPaywallStatus.loaded &&
        state.status != PlusPaywallStatus.failed) {
      return;
    }
    emit(state.copyWith(plan: plan));
  }

  Future<void> subscribe() async {
    final pkg = state.selectedPackage;
    if (pkg == null) return;
    emit(state.copyWith(status: PlusPaywallStatus.purchasing));
    try {
      await _billing.purchasePackage(pkg);
      await _activateAndPoll();
    } on BillingException catch (e) {
      if (isClosed) return;
      if (e.isUserCancelled) {
        emit(state.copyWith(status: PlusPaywallStatus.loaded));
        return;
      }
      // Ask-to-Buy / SCA approval can take hours/days — never poll for it.
      if (e.code == 'paymentPendingError') {
        emit(state.copyWith(status: PlusPaywallStatus.pending));
        return;
      }
      final kind = e.code == 'productAlreadyPurchasedError'
          ? PlusFailureKind.alreadyPurchased
          : PlusFailureKind.generic;
      emit(state.copyWith(status: PlusPaywallStatus.failed, failureKind: kind));
    }
  }

  Future<void> restore() async {
    emit(state.copyWith(status: PlusPaywallStatus.purchasing));
    try {
      final info = await _billing.restorePurchases();
      if (isClosed) return;
      // RC itself reports no active entitlements — skip the poll entirely.
      if (info.entitlements.active.isEmpty) {
        emit(
          state.copyWith(
            status: PlusPaywallStatus.loaded,
            notice: 'No previous purchase to restore.',
          ),
        );
        return;
      }
      await _activateAndPoll();
    } on BillingException catch (e) {
      if (isClosed) return;
      if (e.isUserCancelled) {
        emit(state.copyWith(status: PlusPaywallStatus.loaded));
        return;
      }
      emit(state.copyWith(status: PlusPaywallStatus.failed));
    }
  }

  /// Polls server truth until Plus is confirmed, else falls to the optimistic
  /// timeout. Used after a successful purchase or a restore with active RC
  /// entitlements — never for pending approvals.
  Future<void> _activateAndPoll() async {
    if (isClosed) return;
    emit(state.copyWith(status: PlusPaywallStatus.activating));
    for (var attempt = 0; attempt < _pollAttempts; attempt++) {
      await Future<void>.delayed(_pollInterval);
      if (isClosed) return;
      try {
        final entitlement = await _repository.fetchEntitlement();
        if (isClosed) return;
        if (entitlement.hasPlus) {
          emit(
            state.copyWith(
              status: PlusPaywallStatus.success,
              expiryDateLabel: _expiryDateLabel(entitlement),
              successInTrial: entitlement.inTrial,
            ),
          );
          return;
        }
      } on ApiException {
        // Transient — keep polling; the timeout path handles giving up.
      }
    }
    if (isClosed) return;
    emit(state.copyWith(status: PlusPaywallStatus.timeout));
  }

  /// Rows whose flag is on, or the full catalog if that's none — an empty
  /// "what's included" is worse than naming a feature whose flag is off.
  List<PlusFeature> _visibleFeatures() {
    final enabled = plusFeatures
        .where((f) => _featureFlags.isEnabled(f.flag))
        .toList();
    return enabled.isEmpty ? plusFeatures : enabled;
  }

  /// Intro-offer eligibility keyed by product id — checked per product because
  /// monthly/annual can differ (asymmetric offers, separate iOS sub groups).
  Future<Map<String, bool>> _trialEligibility(List<Package?> packages) async {
    final ids = packages
        .whereType<Package>()
        .map((p) => p.storeProduct.identifier)
        .toList();
    final results = await Future.wait(
      ids.map(_billing.isEligibleForIntroOffer),
    );
    return {for (var i = 0; i < ids.length; i++) ids[i]: results[i]};
  }

  int? _savingsPercent(Package? monthly, Package? annual) {
    if (monthly == null || annual == null) return null;
    final monthlyTotal = monthly.storeProduct.price * 12;
    if (monthlyTotal <= 0) return null;
    final pct = ((1 - annual.storeProduct.price / monthlyTotal) * 100).round();
    return pct > 0 ? pct : null;
  }

  String? _expiryDateLabel(PlusEntitlement entitlement) {
    final expires = entitlement.expiresAt;
    return expires == null ? null : formatShortDate(expires);
  }
}
