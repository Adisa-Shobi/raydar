import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/billing/billing_exception.dart';
import 'package:raydar_mobile/core/billing/billing_service.dart';

void main() {
  // With no API key injected, BillingService runs in noop mode and must never
  // touch the static Purchases SDK (which has no platform channel under test).
  // Lifecycle methods silently noop; the SDK-backed methods throw a typed
  // BillingException instead of hitting the unconfigured SDK.
  group('BillingService noop mode (empty API keys)', () {
    final service = BillingService(iosApiKey: '', androidApiKey: '');

    test('configure() completes without error', () {
      expect(service.configure(), completes);
    });

    test('logIn() no-ops without error', () {
      expect(service.logIn('user-123'), completes);
    });

    test('logOut() no-ops without error', () {
      expect(service.logOut(), completes);
    });

    test('getCurrentOffering() throws a BillingException', () {
      expect(
        service.getCurrentOffering(),
        throwsA(
          isA<BillingException>().having(
            (e) => e.code,
            'code',
            'billingUnavailable',
          ),
        ),
      );
    });

    test('restorePurchases() throws a BillingException', () {
      expect(service.restorePurchases(), throwsA(isA<BillingException>()));
    });

    test('managementUrl() returns null without touching the SDK', () {
      expect(service.managementUrl(), completion(isNull));
    });
  });
}
