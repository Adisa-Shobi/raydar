import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/email_provider.dart';

void main() {
  group('EmailProvider.fromJson', () {
    test('parses available provider with oauth_provider', () {
      final json = {
        'code': 'gmail',
        'name': 'Gmail',
        'logo_url': 'https://example.com/gmail.png',
        'available': true,
        'oauth_provider': 'google',
      };

      final provider = EmailProvider.fromJson(json);

      expect(provider.code, 'gmail');
      expect(provider.name, 'Gmail');
      expect(provider.logoUrl, 'https://example.com/gmail.png');
      expect(provider.available, isTrue);
      expect(provider.oauthProvider, 'google');
    });

    test('parses unavailable provider without oauth_provider', () {
      final json = {
        'code': 'outlook',
        'name': 'Microsoft Outlook',
        'logo_url': 'https://example.com/outlook.png',
        'available': false,
      };

      final provider = EmailProvider.fromJson(json);

      expect(provider.code, 'outlook');
      expect(provider.name, 'Microsoft Outlook');
      expect(provider.available, isFalse);
      expect(provider.oauthProvider, isNull);
    });

    test('parses null oauth_provider as null', () {
      final json = {
        'code': 'yahoo',
        'name': 'Yahoo Mail',
        'logo_url': 'https://example.com/yahoo.png',
        'available': false,
        'oauth_provider': null,
      };

      final provider = EmailProvider.fromJson(json);

      expect(provider.oauthProvider, isNull);
    });
  });
}
