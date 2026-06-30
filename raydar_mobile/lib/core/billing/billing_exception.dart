import 'package:flutter/services.dart';
import 'package:purchases_flutter/purchases_flutter.dart';

/// Typed billing error, mirroring the network layer's `ApiException`. User
/// cancellation is surfaced via [isUserCancelled] so callers treat it as a
/// normal flow rather than an error.
class BillingException implements Exception {
  const BillingException({
    required this.code,
    required this.message,
    this.isUserCancelled = false,
  });

  /// The RevenueCat error code name (e.g. `purchaseCancelledError`).
  final String code;
  final String message;
  final bool isUserCancelled;

  /// Maps a RevenueCat [PlatformException] to a typed [BillingException].
  factory BillingException.fromRevenueCat(PlatformException e) {
    final errorCode = PurchasesErrorHelper.getErrorCode(e);
    return BillingException(
      code: errorCode.name,
      message: _messageFor(errorCode),
      isUserCancelled: errorCode == PurchasesErrorCode.purchaseCancelledError,
    );
  }

  static String _messageFor(PurchasesErrorCode code) {
    switch (code) {
      case PurchasesErrorCode.purchaseCancelledError:
        return 'Purchase cancelled.';
      case PurchasesErrorCode.networkError:
        return 'Unable to connect. Please check your internet connection.';
      case PurchasesErrorCode.purchaseNotAllowedError:
        return 'Purchases are not allowed on this device.';
      case PurchasesErrorCode.paymentPendingError:
        return "Your payment is pending. We'll update you once it clears.";
      case PurchasesErrorCode.productAlreadyPurchasedError:
        return 'You already own this subscription. Try restoring purchases.';
      case PurchasesErrorCode.storeProblemError:
        return 'The app store is having trouble. Please try again later.';
      default:
        return 'Something went wrong. Please try again.';
    }
  }

  @override
  String toString() => 'BillingException($code): $message';
}
