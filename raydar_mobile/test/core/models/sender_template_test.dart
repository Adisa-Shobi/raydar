import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/sender_template.dart';

void main() {
  group('SenderTemplate', () {
    final validJson = {
      'id': 'tmpl-1',
      'provider_name': 'Chase Bank',
      'sender_email': 'alerts@chase.com',
      'version': 1,
      'is_current': true,
      'category_default': 'banking',
      'logo_url': 'https://example.com/logo.png',
      'regions': ['us', 'gb'],
      'created_at': '2025-01-15T10:00:00Z',
    };

    group('fromJson', () {
      test('parses valid JSON with all fields', () {
        final template = SenderTemplate.fromJson(validJson);

        expect(template.id, 'tmpl-1');
        expect(template.providerName, 'Chase Bank');
        expect(template.senderEmail, 'alerts@chase.com');
        expect(template.version, 1);
        expect(template.isCurrent, isTrue);
        expect(template.categoryDefault, 'banking');
        expect(template.logoUrl, 'https://example.com/logo.png');
        expect(template.regions, ['us', 'gb']);
        expect(template.createdAt, isA<DateTime>());
      });

      test('parses JSON with null optional fields', () {
        final json = Map<String, dynamic>.from(validJson)
          ..['category_default'] = null
          ..['logo_url'] = null;

        final template = SenderTemplate.fromJson(json);

        expect(template.categoryDefault, isNull);
        expect(template.logoUrl, isNull);
      });

      test('defaults regions to empty list when null', () {
        final json = Map<String, dynamic>.from(validJson)..['regions'] = null;

        final template = SenderTemplate.fromJson(json);

        expect(template.regions, isEmpty);
      });
    });
  });
}
