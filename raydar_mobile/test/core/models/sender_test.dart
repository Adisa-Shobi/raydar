import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/sender.dart';

void main() {
  group('Sender', () {
    final validJson = {
      'id': 'sender-1',
      'user_id': 'user-123',
      'provider_name': 'Chase Bank',
      'email_provider': 'gmail',
      'email_pattern': 'alerts@chase.com',
      'is_active': true,
      'template_id': 'tmpl-1',
      'template_version': 2,
      'created_at': '2025-01-15T10:00:00Z',
      'updated_at': '2025-01-15T12:00:00Z',
    };

    group('fromJson', () {
      test('parses valid JSON with all fields', () {
        final sender = Sender.fromJson(validJson);

        expect(sender.id, 'sender-1');
        expect(sender.userId, 'user-123');
        expect(sender.providerName, 'Chase Bank');
        expect(sender.emailProvider, 'gmail');
        expect(sender.emailPattern, 'alerts@chase.com');
        expect(sender.isActive, isTrue);
        expect(sender.templateId, 'tmpl-1');
        expect(sender.templateVersion, 2);
        expect(sender.createdAt, isA<DateTime>());
        expect(sender.updatedAt, isA<DateTime>());
      });

      test('parses JSON with null optional fields', () {
        final json = Map<String, dynamic>.from(validJson)
          ..['template_id'] = null
          ..['template_version'] = null;

        final sender = Sender.fromJson(json);

        expect(sender.templateId, isNull);
        expect(sender.templateVersion, isNull);
      });
    });

    group('copyWith', () {
      test('copies with updated isActive', () {
        final sender = Sender.fromJson(validJson);
        final updated = sender.copyWith(isActive: false);

        expect(updated.isActive, isFalse);
        expect(updated.id, sender.id);
        expect(updated.providerName, sender.providerName);
      });

      test('preserves all fields when no arguments given', () {
        final sender = Sender.fromJson(validJson);
        final copy = sender.copyWith();

        expect(copy.id, sender.id);
        expect(copy.userId, sender.userId);
        expect(copy.providerName, sender.providerName);
        expect(copy.emailProvider, sender.emailProvider);
        expect(copy.emailPattern, sender.emailPattern);
        expect(copy.isActive, sender.isActive);
        expect(copy.templateId, sender.templateId);
        expect(copy.templateVersion, sender.templateVersion);
      });
    });
  });
}
