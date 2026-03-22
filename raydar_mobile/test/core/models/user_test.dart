import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/user.dart';

void main() {
  group('User.fromJson', () {
    test('parses valid JSON', () {
      final json = {
        'id': 'u-1',
        'email': 'test@example.com',
        'provider': 'google',
        'email_verified': true,
        'notification_topic': 'topic-abc',
      };

      final user = User.fromJson(json);

      expect(user.id, 'u-1');
      expect(user.email, 'test@example.com');
      expect(user.provider, 'google');
      expect(user.emailVerified, isTrue);
      expect(user.notificationTopic, 'topic-abc');
    });

    test('parses email_verified as false', () {
      final json = {
        'id': 'u-2',
        'email': 'new@example.com',
        'provider': 'email',
        'email_verified': false,
        'notification_topic': 'topic-def',
      };

      final user = User.fromJson(json);

      expect(user.emailVerified, isFalse);
    });
  });
}
