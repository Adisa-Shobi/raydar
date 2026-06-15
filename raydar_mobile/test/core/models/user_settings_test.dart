import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/models.dart';

void main() {
  group('NotificationPreferences', () {
    test('fromJson parses channel matrix', () {
      final json = {
        'channels': {
          'weekly_brief': {'push': false, 'email': false, 'in_app': true},
          'large_transaction': {'push': true, 'email': true, 'in_app': true},
          'review_needed': {'push': true, 'email': false, 'in_app': true},
        },
        'thresholds': {
          'large_transaction_threshold': 250.0,
          'monthly_spending_limit': 5000.0,
        },
      };

      final prefs = NotificationPreferences.fromJson(json);

      expect(prefs.weeklyBrief, isFalse);
      expect(prefs.spendingAlerts, isTrue);
      expect(prefs.largeTransactionThreshold, 250.0);
      expect(prefs.monthlySpendingLimit, 5000.0);
      expect(prefs.reviewNeeded, isTrue);
    });

    test('fromJson uses convenience-getter defaults for empty input', () {
      final prefs = NotificationPreferences.fromJson(const {});

      // Defaults from convenience getters when channels map is empty.
      expect(prefs.weeklyBrief, isFalse);
      expect(prefs.spendingAlerts, isTrue);
      expect(prefs.largeTransactionThreshold, 100.0);
      expect(prefs.monthlySpendingLimit, 0.0);
      expect(prefs.reviewNeeded, isFalse);
    });

    test('toJson emits channels + thresholds shape', () {
      const prefs = NotificationPreferences(
        thresholds: NotificationThresholds(largeTransactionThreshold: 500),
      );

      final json = prefs.toJson();

      expect(json.containsKey('channels'), isTrue);
      expect(json.containsKey('thresholds'), isTrue);
      expect(
        (json['thresholds']
            as Map<String, dynamic>)['large_transaction_threshold'],
        500.0,
      );
    });

    test('toggle helpers flip convenience getters', () {
      const prefs = NotificationPreferences();

      final withWeekly = prefs.withWeeklyBriefToggled();
      expect(withWeekly.weeklyBrief, isTrue);
      expect(withWeekly.reviewNeeded, isFalse); // unchanged

      final withReview = prefs.withReviewNeededToggled();
      expect(withReview.reviewNeeded, isTrue);
      expect(withReview.weeklyBrief, isFalse); // unchanged
    });

    test('copyWith updates channels, leaves thresholds unchanged', () {
      const prefs = NotificationPreferences();
      final updated = prefs.copyWith(
        channels: const {'weekly_brief': ChannelPrefs(push: true, email: true)},
      );

      expect(updated.weeklyBrief, isTrue);
      expect(updated.largeTransactionThreshold, 100.0); // default unchanged
    });

    test('equality compares channels and thresholds', () {
      const a = NotificationPreferences();
      const b = NotificationPreferences();
      final c = NotificationPreferences(
        channels: const {'weekly_brief': ChannelPrefs(push: true)},
      );

      expect(a, equals(b));
      expect(a, isNot(equals(c)));
    });
  });

  group('UserSettings', () {
    test('fromJson parses valid JSON', () {
      final json = {
        'timezone': 'America/New_York',
        'date_format': 'MM/dd/yyyy',
        'base_currency': 'EUR',
        'notification_preferences': {
          'channels': {
            'large_transaction': {'push': true, 'email': true, 'in_app': true},
            'review_needed': {'push': true, 'email': false, 'in_app': true},
          },
          'thresholds': {
            'large_transaction_threshold': 200.0,
            'monthly_spending_limit': 1000.0,
          },
        },
      };

      final settings = UserSettings.fromJson(json);

      expect(settings.timezone, 'America/New_York');
      expect(settings.dateFormat, 'MM/dd/yyyy');
      expect(settings.baseCurrency, 'EUR');
      expect(settings.notificationPreferences.spendingAlerts, isTrue);
      expect(settings.notificationPreferences.largeTransactionThreshold, 200.0);
    });

    test('fromJson uses defaults for missing fields', () {
      final settings = UserSettings.fromJson(const {});

      expect(settings.timezone, 'UTC');
      expect(settings.dateFormat, 'yyyy-MM-dd');
      expect(settings.baseCurrency, 'USD');
      expect(settings.countryOfResidence, '');
      expect(settings.countriesOfBanking, isEmpty);
      expect(settings.notificationPreferences.weeklyBrief, isFalse);
    });

    test('fromJson parses country fields when present', () {
      final json = {
        'country_of_residence': 'US',
        'countries_of_banking': ['US', 'NG'],
      };

      final settings = UserSettings.fromJson(json);

      expect(settings.countryOfResidence, 'US');
      expect(settings.countriesOfBanking, ['US', 'NG']);
    });

    test('fromJson defaults countries_of_banking when value is null', () {
      final json = {'countries_of_banking': null};

      final settings = UserSettings.fromJson(json);

      expect(settings.countriesOfBanking, isEmpty);
    });

    test('toJson emits country fields', () {
      const settings = UserSettings(
        countryOfResidence: 'US',
        countriesOfBanking: ['US', 'NG'],
      );

      final json = settings.toJson();

      expect(json['country_of_residence'], 'US');
      expect(json['countries_of_banking'], ['US', 'NG']);
    });

    test('toJson emits empty defaults', () {
      const settings = UserSettings();

      final json = settings.toJson();

      expect(json['country_of_residence'], '');
      expect(json['countries_of_banking'], isEmpty);
    });

    test('copyWith updates targeted fields', () {
      const settings = UserSettings();
      final updated = settings.copyWith(
        baseCurrency: 'GBP',
        timezone: 'Europe/London',
      );

      expect(updated.baseCurrency, 'GBP');
      expect(updated.timezone, 'Europe/London');
      expect(updated.dateFormat, 'yyyy-MM-dd'); // unchanged
    });

    test('copyWith honors country fields', () {
      const settings = UserSettings();
      final updated = settings.copyWith(
        countryOfResidence: 'NG',
        countriesOfBanking: const ['NG', 'KE'],
      );

      expect(updated.countryOfResidence, 'NG');
      expect(updated.countriesOfBanking, ['NG', 'KE']);
      expect(updated.baseCurrency, 'USD'); // unchanged
    });

    test('equality compares all fields', () {
      const a = UserSettings();
      const b = UserSettings();
      const c = UserSettings(baseCurrency: 'EUR');

      expect(a, equals(b));
      expect(a, isNot(equals(c)));
    });

    test('equality differs by country_of_residence', () {
      const a = UserSettings(countryOfResidence: 'US');
      const b = UserSettings(countryOfResidence: 'NG');

      expect(a, isNot(equals(b)));
    });

    test('equality differs by countries_of_banking', () {
      const a = UserSettings(countriesOfBanking: ['US']);
      const b = UserSettings(countriesOfBanking: ['NG']);
      const c = UserSettings(countriesOfBanking: ['US']);

      expect(a, equals(c));
      expect(a, isNot(equals(b)));
      expect(a.hashCode, c.hashCode);
    });
  });

  group('Currency', () {
    test('fromJson parses valid JSON', () {
      final json = {
        'code': 'USD',
        'name': 'US Dollar',
        'symbol': '\$',
        'decimal_places': 2,
      };

      final currency = Currency.fromJson(json);

      expect(currency.code, 'USD');
      expect(currency.name, 'US Dollar');
      expect(currency.symbol, '\$');
      expect(currency.decimalPlaces, 2);
    });

    test('displayLabel formats correctly', () {
      const currency = Currency(
        code: 'EUR',
        name: 'Euro',
        symbol: '€',
        decimalPlaces: 2,
      );

      expect(currency.displayLabel, '€ EUR — Euro');
    });
  });
}
