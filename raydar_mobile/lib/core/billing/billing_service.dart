import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:purchases_flutter/purchases_flutter.dart';
import 'package:raydar_mobile/core/billing/billing_exception.dart';
import 'package:raydar_mobile/core/config/app_config.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';

/// Thin wrapper over the RevenueCat SDK. `logIn` sets the RC `app_user_id` to
/// the Raydar UUID so the backend webhook resolver can match the subscriber;
/// Plus status is read server-side via `BillingRepository`, never from here.
///
/// Without an injected API key, lifecycle methods noop (mirrors
/// `FeatureFlagsService`) while SDK-backed methods throw [BillingException].
class BillingService {
  BillingService({String? iosApiKey, String? androidApiKey, String? offeringId})
    : _iosApiKey = iosApiKey ?? AppConfig.revenueCatIosApiKey,
      _androidApiKey = androidApiKey ?? AppConfig.revenueCatAndroidApiKey,
      _offeringId = offeringId ?? AppConfig.revenueCatOfferingId;

  final String _iosApiKey;
  final String _androidApiKey;
  final String _offeringId;

  static const _unavailable = BillingException(
    code: 'billingUnavailable',
    message: 'Billing is not available right now.',
  );

  String get _apiKey => Platform.isIOS ? _iosApiKey : _androidApiKey;
  bool get _hasKey => _apiKey.isNotEmpty;

  Future<void> configure() async {
    if (!_hasKey) {
      AppLogger.info('Billing: noop mode (RevenueCat API key empty)');
      return;
    }
    if (kDebugMode) {
      await Purchases.setLogLevel(LogLevel.debug);
    }
    // No appUserID — stays anonymous until logIn aliases to the Raydar UUID.
    await Purchases.configure(PurchasesConfiguration(_apiKey));
    AppLogger.info('Billing: configured');
  }

  Future<void> logIn(String userId) async {
    if (!_hasKey) return;
    await Purchases.logIn(userId);
  }

  Future<void> logOut() async {
    if (!_hasKey) return;
    await Purchases.logOut();
  }

  /// Registers a RevenueCat CustomerInfo listener. Used only as a *trigger* to
  /// re-fetch server-truth entitlement, never to gate Plus. Noop when keyless.
  void addCustomerInfoUpdateListener(void Function(CustomerInfo) listener) {
    if (!_hasKey) return;
    Purchases.addCustomerInfoUpdateListener(listener);
  }

  /// Removes a listener registered via [addCustomerInfoUpdateListener]. Noop
  /// when keyless. Pass the same function reference that was added.
  void removeCustomerInfoUpdateListener(void Function(CustomerInfo) listener) {
    if (!_hasKey) return;
    Purchases.removeCustomerInfoUpdateListener(listener);
  }

  /// Whether [productId] can still show intro-offer (free trial) copy. iOS
  /// reports real eligibility; Android always returns unknown (Play dedupes
  /// trials itself), so unknown is treated as eligible. Defaults to eligible
  /// when keyless or on error so copy never hides spuriously.
  Future<bool> isEligibleForIntroOffer(String productId) async {
    if (!_hasKey) return true;
    try {
      final result = await Purchases.checkTrialOrIntroductoryPriceEligibility([
        productId,
      ]);
      final status = result[productId]?.status;
      return status !=
              IntroEligibilityStatus.introEligibilityStatusIneligible &&
          status !=
              IntroEligibilityStatus.introEligibilityStatusNoIntroOfferExists;
    } on PlatformException catch (e) {
      AppLogger.warning('Intro eligibility check failed: ${e.message}');
      return true;
    }
  }

  /// Falls back to the dashboard's current offering if unset or not found.
  Future<Offering?> getCurrentOffering() async {
    if (!_hasKey) throw _unavailable;
    try {
      final offerings = await Purchases.getOfferings();
      if (_offeringId.isEmpty) return offerings.current;
      final configured = offerings.all[_offeringId];
      if (configured == null) {
        AppLogger.warning(
          'Billing: offering "$_offeringId" not found, using current',
        );
      }
      return configured ?? offerings.current;
    } on PlatformException catch (e) {
      throw BillingException.fromRevenueCat(e);
    }
  }

  Future<PurchaseResult> purchasePackage(Package package) async {
    if (!_hasKey) throw _unavailable;
    try {
      return await Purchases.purchase(PurchaseParams.package(package));
    } on PlatformException catch (e) {
      throw BillingException.fromRevenueCat(e);
    }
  }

  Future<CustomerInfo> restorePurchases() async {
    if (!_hasKey) throw _unavailable;
    try {
      return await Purchases.restorePurchases();
    } on PlatformException catch (e) {
      throw BillingException.fromRevenueCat(e);
    }
  }

  /// The store's native manage-subscription URL for the current customer, or
  /// null when keyless/unavailable — callers fall back to a generic store link.
  Future<String?> managementUrl() async {
    if (!_hasKey) return null;
    try {
      final info = await Purchases.getCustomerInfo();
      return info.managementURL;
    } on PlatformException catch (e) {
      AppLogger.warning('Fetching management URL failed: ${e.message}');
      return null;
    }
  }
}
