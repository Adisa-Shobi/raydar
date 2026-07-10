import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:raydar_mobile/core/notifications/notification_reminder_store.dart';

void main() {
  group('NotificationReminderStore', () {
    late NotificationReminderStore store;

    setUp(() async {
      SharedPreferences.setMockInitialValues({});
      final prefs = await SharedPreferences.getInstance();
      store = NotificationReminderStore(prefs);
    });

    test('shouldShow is true with no prior dismissal', () async {
      expect(await store.shouldShow(), isTrue);
    });

    test(
      'shouldShow is false immediately after a dismissal (snoozed)',
      () async {
        await store.dismiss();
        expect(await store.shouldShow(), isFalse);
      },
    );

    test(
      'shouldShow is true again once the snooze window has passed',
      () async {
        await store.dismiss();
        final prefs = await SharedPreferences.getInstance();
        final past = DateTime.now().subtract(const Duration(seconds: 1));
        await prefs.setString(
          'notif_reminder_snooze_until',
          past.toIso8601String(),
        );
        expect(await store.shouldShow(), isTrue);
      },
    );

    test('shouldShow is permanently false after two dismissals', () async {
      await store.dismiss();
      final prefs = await SharedPreferences.getInstance();
      final past = DateTime.now().subtract(const Duration(seconds: 1));
      await prefs.setString(
        'notif_reminder_snooze_until',
        past.toIso8601String(),
      );
      await store.dismiss();
      expect(await store.shouldShow(), isFalse);

      // Even once the second snooze window would have passed, it stays hidden.
      await prefs.setString(
        'notif_reminder_snooze_until',
        past.toIso8601String(),
      );
      expect(await store.shouldShow(), isFalse);
    });

    test('clear() resets dismissal state', () async {
      await store.dismiss();
      await store.dismiss();
      await store.clear();
      expect(await store.shouldShow(), isTrue);
    });
  });
}
