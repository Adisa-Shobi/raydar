import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/notifications/notification_route_resolver.dart';

void main() {
  group('resolveNotificationRoute', () {
    test('returns the path verbatim when route is an absolute path', () {
      expect(
        resolveNotificationRoute({'route': '/transactions/abc-123'}),
        '/transactions/abc-123',
      );
      expect(
        resolveNotificationRoute({'route': '/review-queue'}),
        '/review-queue',
      );
      expect(resolveNotificationRoute({'route': '/'}), '/');
    });

    test('trims surrounding whitespace', () {
      expect(
        resolveNotificationRoute({'route': '  /transactions/1  '}),
        '/transactions/1',
      );
    });

    test('returns null when route is missing', () {
      expect(resolveNotificationRoute({}), isNull);
      expect(resolveNotificationRoute({'type': 'large_transaction'}), isNull);
    });

    test('returns null when route is empty or whitespace', () {
      expect(resolveNotificationRoute({'route': ''}), isNull);
      expect(resolveNotificationRoute({'route': '   '}), isNull);
    });

    test('returns null when route is not absolute', () {
      expect(resolveNotificationRoute({'route': 'transactions/1'}), isNull);
      expect(resolveNotificationRoute({'route': 'http://x'}), isNull);
    });
  });
}
