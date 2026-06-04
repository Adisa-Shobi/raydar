import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:purchases_flutter/purchases_flutter.dart';
import 'package:raydar_mobile/core/billing/billing_exception.dart';

PlatformException _exceptionFor(PurchasesErrorCode code) =>
    PlatformException(code: code.index.toString(), message: 'native message');

void main() {
  group('BillingException.fromRevenueCat', () {
    test('flags user cancellation as a non-error signal', () {
      final e = BillingException.fromRevenueCat(
        _exceptionFor(PurchasesErrorCode.purchaseCancelledError),
      );

      expect(e.isUserCancelled, isTrue);
      expect(e.code, 'purchaseCancelledError');
    });

    test('maps network errors with a connection message', () {
      final e = BillingException.fromRevenueCat(
        _exceptionFor(PurchasesErrorCode.networkError),
      );

      expect(e.isUserCancelled, isFalse);
      expect(e.code, 'networkError');
      expect(e.message, contains('internet connection'));
    });

    test('maps already-purchased to a restore hint', () {
      final e = BillingException.fromRevenueCat(
        _exceptionFor(PurchasesErrorCode.productAlreadyPurchasedError),
      );

      expect(e.code, 'productAlreadyPurchasedError');
      expect(e.message, contains('restoring'));
    });

    test('falls back to a generic message for unmapped codes', () {
      final e = BillingException.fromRevenueCat(
        _exceptionFor(PurchasesErrorCode.unknownError),
      );

      expect(e.isUserCancelled, isFalse);
      expect(e.code, 'unknownError');
      expect(e.message, 'Something went wrong. Please try again.');
    });

    test('maps out-of-range codes to unknownError', () {
      final e = BillingException.fromRevenueCat(
        PlatformException(code: '99999'),
      );

      expect(e.code, 'unknownError');
    });
  });
}
