import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/features/auth/models/auth_response.dart';

void main() {
  group('AuthResponse.fromJson', () {
    test('parses nested user and token', () {
      final json = {
        'user': {
          'id': 'u-1',
          'email': 'test@example.com',
          'provider': 'email',
          'email_verified': true,
          'onboarding_complete': false,
          'notification_topic': 'topic-abc',
        },
        'token': {
          'access_token': 'access-abc',
          'refresh_token': 'refresh-xyz',
          'expires_at': 1700000000,
          'token_type': 'Bearer',
        },
      };

      final response = AuthResponse.fromJson(json);

      expect(response.user.id, 'u-1');
      expect(response.user.email, 'test@example.com');
      expect(response.user.onboardingComplete, isFalse);
      expect(response.token.accessToken, 'access-abc');
      expect(response.token.refreshToken, 'refresh-xyz');
    });

    test('parses onboarding_complete as true for returning user', () {
      final json = {
        'user': {
          'id': 'u-2',
          'email': 'returning@example.com',
          'provider': 'google',
          'email_verified': true,
          'onboarding_complete': true,
          'notification_topic': 'topic-def',
        },
        'token': {
          'access_token': 'access-def',
          'refresh_token': 'refresh-abc',
          'expires_at': 1700000000,
          'token_type': 'Bearer',
        },
      };

      final response = AuthResponse.fromJson(json);

      expect(response.user.onboardingComplete, isTrue);
    });
  });
}
