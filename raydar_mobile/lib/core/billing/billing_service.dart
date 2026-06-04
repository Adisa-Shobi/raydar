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
  BillingService({String? iosApiKey, String? androidApiKey})
    : _iosApiKey = iosApiKey ?? AppConfig.revenueCatIosApiKey,
      _androidApiKey = androidApiKey ?? AppConfig.revenueCatAndroidApiKey;

  final String _iosApiKey;
  final String _androidApiKey;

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

  Future<Offerings> getOfferings() async {
    if (!_hasKey) throw _unavailable;
    try {
      return await Purchases.getOfferings();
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
}
