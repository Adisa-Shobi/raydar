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

    test('parses user_hash when present', () {
      final json = {
        'id': 'u-4',
        'email': 'h@example.com',
        'provider': 'email',
        'email_verified': true,
        'onboarding_complete': true,
        'notification_topic': 'topic-h',
        'user_hash': 'abc123',
      };
      expect(User.fromJson(json).userHash, 'abc123');
    });

    test('defaults user_hash to empty when key absent', () {
      final json = {
        'id': 'u-5',
        'email': 'h@example.com',
        'provider': 'email',
        'email_verified': true,
        'onboarding_complete': true,
        'notification_topic': 'topic-h',
      };
      expect(User.fromJson(json).userHash, '');
    });

    test('defaults user_hash to empty when value is null', () {
      final json = {
        'id': 'u-6',
        'email': 'h@example.com',
        'provider': 'email',
        'email_verified': true,
        'onboarding_complete': true,
        'notification_topic': 'topic-h',
        'user_hash': null,
      };
      expect(User.fromJson(json).userHash, '');
    });

    test('parses country fields when present', () {
      final json = {
        'id': 'u-7',
        'email': 'c@example.com',
        'provider': 'email',
        'email_verified': true,
        'onboarding_complete': true,
        'notification_topic': 'topic-c',
        'country_of_residence': 'US',
        'countries_of_banking': ['US', 'NG'],
      };

      final user = User.fromJson(json);

      expect(user.countryOfResidence, 'US');
      expect(user.countriesOfBanking, ['US', 'NG']);
    });

    test('defaults country fields when keys absent', () {
      final json = {
        'id': 'u-8',
        'email': 'c@example.com',
        'provider': 'email',
        'email_verified': true,
        'onboarding_complete': true,
        'notification_topic': 'topic-c',
      };

      final user = User.fromJson(json);

      expect(user.countryOfResidence, '');
      expect(user.countriesOfBanking, isEmpty);
    });

    test('defaults countries_of_banking when value is null', () {
      final json = {
        'id': 'u-9',
        'email': 'c@example.com',
        'provider': 'email',
        'email_verified': true,
        'onboarding_complete': true,
        'notification_topic': 'topic-c',
        'countries_of_banking': null,
      };

      final user = User.fromJson(json);

      expect(user.countriesOfBanking, isEmpty);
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

    test('updates userHash without affecting other fields', () {
      final copy = user.copyWith(userHash: 'h-new');

      expect(copy.userHash, 'h-new');
      expect(copy.id, user.id);
      expect(copy.email, user.email);
    });

    test('updates country fields without affecting others', () {
      final copy = user.copyWith(
        countryOfResidence: 'US',
        countriesOfBanking: const ['US', 'NG'],
      );

      expect(copy.countryOfResidence, 'US');
      expect(copy.countriesOfBanking, ['US', 'NG']);
      expect(copy.id, user.id);
      expect(copy.email, user.email);
    });
  });
}
