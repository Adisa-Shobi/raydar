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
        'onboarding_complete': false,
        'notification_topic': 'topic-abc',
      };

      final user = User.fromJson(json);

      expect(user.id, 'u-1');
      expect(user.email, 'test@example.com');
      expect(user.provider, 'google');
      expect(user.emailVerified, isTrue);
      expect(user.onboardingComplete, isFalse);
      expect(user.notificationTopic, 'topic-abc');
    });

    test('parses onboarding_complete as true', () {
      final json = {
        'id': 'u-2',
        'email': 'done@example.com',
        'provider': 'email',
        'email_verified': true,
        'onboarding_complete': true,
        'notification_topic': 'topic-def',
      };

      final user = User.fromJson(json);

      expect(user.onboardingComplete, isTrue);
    });

    test('parses email_verified as false', () {
      final json = {
        'id': 'u-3',
        'email': 'new@example.com',
        'provider': 'email',
        'email_verified': false,
        'onboarding_complete': false,
        'notification_topic': 'topic-ghi',
      };

      final user = User.fromJson(json);

      expect(user.emailVerified, isFalse);
    });

    test('parses created_at when present', () {
      final json = {
        'id': 'u-10',
        'email': 't@example.com',
        'provider': 'email',
        'email_verified': true,
        'onboarding_complete': false,
        'notification_topic': 'topic-x',
        'created_at': '2023-01-15T12:00:00.000Z',
      };

      final user = User.fromJson(json);

      expect(user.createdAt, DateTime.utc(2023, 1, 15, 12, 0, 0));
    });

    test('createdAt is null when created_at key absent', () {
      final json = {
        'id': 'u-11',
        'email': 't@example.com',
        'provider': 'email',
        'email_verified': true,
        'onboarding_complete': false,
        'notification_topic': 'topic-x',
      };

      expect(User.fromJson(json).createdAt, isNull);
    });

    test('createdAt is null when created_at is null', () {
      final json = {
        'id': 'u-12',
        'email': 't@example.com',
        'provider': 'email',
        'email_verified': true,
        'onboarding_complete': false,
        'notification_topic': 'topic-x',
        'created_at': null,
      };

      expect(User.fromJson(json).createdAt, isNull);
    });
  });

  group('User.copyWith', () {
    const user = User(
      id: 'u-1',
      email: 'test@example.com',
      provider: 'email',
      emailVerified: true,
      onboardingComplete: false,
      notificationTopic: 'topic-abc',
    );

    test('returns identical user when no fields specified', () {
      final copy = user.copyWith();

      expect(copy.id, user.id);
      expect(copy.email, user.email);
      expect(copy.onboardingComplete, user.onboardingComplete);
    });

    test('updates onboardingComplete', () {
      final copy = user.copyWith(onboardingComplete: true);

      expect(copy.onboardingComplete, isTrue);
      expect(copy.id, user.id);
      expect(copy.email, user.email);
    });

    test('updates email without affecting other fields', () {
      final copy = user.copyWith(email: 'new@example.com');

      expect(copy.email, 'new@example.com');
      expect(copy.onboardingComplete, user.onboardingComplete);
      expect(copy.id, user.id);
    });

    test('sets createdAt via copyWith', () {
      final ts = DateTime.utc(2023, 6, 1);
      final copy = user.copyWith(createdAt: ts);

      expect(copy.createdAt, ts);
      expect(copy.id, user.id);
    });

    test('preserves existing createdAt when not specified', () {
      final ts = DateTime.utc(2023, 6, 1);
      const base = User(
        id: 'u-1',
        email: 'test@example.com',
        provider: 'email',
        emailVerified: true,
        onboardingComplete: false,
        notificationTopic: 'topic-abc',
      );
      final withDate = base.copyWith(createdAt: ts);
      final copy = withDate.copyWith(email: 'other@example.com');

      expect(copy.createdAt, ts);
    });
  });
}
