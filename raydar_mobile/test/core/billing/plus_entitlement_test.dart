import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/billing/plus_entitlement.dart';

void main() {
  group('PlusEntitlement.fromJson', () {
    test('parses a full active payload', () {
      final json = {
        'has_plus': true,
        'source': 'paid',
        'status': 'active',
        'expires_at': '2026-12-31T23:59:59Z',
        'in_trial': false,
        'will_renew': true,
        'is_family_share': false,
        'region': 'US',
      };

      final e = PlusEntitlement.fromJson(json);

      expect(e.hasPlus, isTrue);
      expect(e.source, 'paid');
      expect(e.status, 'active');
      expect(e.expiresAt, DateTime.utc(2026, 12, 31, 23, 59, 59));
      expect(e.inTrial, isFalse);
      expect(e.willRenew, isTrue);
      expect(e.isFamilyShare, isFalse);
      expect(e.region, 'US');
    });

    test('handles null expires_at', () {
      final json = {'has_plus': true, 'expires_at': null};

      final e = PlusEntitlement.fromJson(json);

      expect(e.expiresAt, isNull);
      expect(e.hasPlus, isTrue);
    });

    test('falls back to safe defaults when fields are missing', () {
      final e = PlusEntitlement.fromJson(const {});

      expect(e.hasPlus, isFalse);
      expect(e.source, '');
      expect(e.status, '');
      expect(e.expiresAt, isNull);
      expect(e.inTrial, isFalse);
      expect(e.willRenew, isFalse);
      expect(e.isFamilyShare, isFalse);
      expect(e.region, '');
    });

    test('returns null expiresAt for an unparseable date', () {
      final e = PlusEntitlement.fromJson({
        'has_plus': false,
        'expires_at': 'not-a-date',
      });

      expect(e.expiresAt, isNull);
    });
  });
}
