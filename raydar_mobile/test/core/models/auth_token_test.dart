import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/auth_token.dart';

void main() {
  group('AuthToken.fromJson', () {
    test('parses valid JSON', () {
      final json = {
        'access_token': 'access-abc',
        'refresh_token': 'refresh-xyz',
        'expires_at': 1700000000,
        'token_type': 'Bearer',
      };

      final token = AuthToken.fromJson(json);

      expect(token.accessToken, 'access-abc');
      expect(token.refreshToken, 'refresh-xyz');
      expect(token.expiresAt, 1700000000);
      expect(token.tokenType, 'Bearer');
    });
  });
}
