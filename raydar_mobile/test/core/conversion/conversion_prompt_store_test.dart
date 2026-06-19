import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:raydar_mobile/core/conversion/conversion_prompt_store.dart';

void main() {
  group('ConversionPromptStore', () {
    late ConversionPromptStore store;

    setUp(() async {
      SharedPreferences.setMockInitialValues({});
      final prefs = await SharedPreferences.getInstance();
      store = ConversionPromptStore(prefs);
    });

    group('snooze', () {
      test('canShow returns false while within snooze window', () async {
        await store.snooze('tenure');
        expect(await store.canShow('tenure'), isFalse);
      });

      test('canShow returns true after snooze expires', () async {
        final prefs = await SharedPreferences.getInstance();
        // Write an already-expired snooze
        final past = DateTime.now().subtract(const Duration(seconds: 1));
        await prefs.setString(
          'conversion_snooze_tenure',
          past.toIso8601String(),
        );
        expect(await store.canShow('tenure'), isTrue);
      });

      test('snooze does not increment show count or session cap', () async {
        await store.snooze('tenure');
        expect(await store.belowShowCap('tenure'), isTrue);
        expect(await store.withinGlobalCap(), isTrue);
      });

      test('clear() wipes the snooze key', () async {
        await store.snooze('tenure');
        await store.clear();
        final prefs = await SharedPreferences.getInstance();
        expect(
          prefs.getKeys().where((k) => k.startsWith('conversion_')),
          isEmpty,
        );
        expect(await store.canShow('tenure'), isTrue);
      });
    });

    group('canShow / markShown cooldown', () {
      test('canShow returns true when no previous record', () async {
        expect(await store.canShow('multi_currency'), isTrue);
      });

      test(
        'returns false when last shown was within default cooldown (1 day ago)',
        () async {
          final prefs = await SharedPreferences.getInstance();
          final oneDay = DateTime.now().subtract(const Duration(days: 1));
          await prefs.setString(
            'conversion_shown_multi_currency',
            oneDay.toIso8601String(),
          );

          expect(await store.canShow('multi_currency'), isFalse);
        },
      );

      test(
        'returns true when last shown was beyond default cooldown (15 days ago)',
        () async {
          final prefs = await SharedPreferences.getInstance();
          final fifteenDays = DateTime.now().subtract(const Duration(days: 15));
          await prefs.setString(
            'conversion_shown_multi_currency',
            fifteenDays.toIso8601String(),
          );

          expect(await store.canShow('multi_currency'), isTrue);
        },
      );

      test('respects custom cooldown duration', () async {
        final prefs = await SharedPreferences.getInstance();
        final twoDaysAgo = DateTime.now().subtract(const Duration(days: 2));
        await prefs.setString(
          'conversion_shown_tenure',
          twoDaysAgo.toIso8601String(),
        );

        // within a 3-day cooldown → false
        expect(
          await store.canShow('tenure', cooldown: const Duration(days: 3)),
          isFalse,
        );
        // within a 1-day cooldown → true
        expect(
          await store.canShow('tenure', cooldown: const Duration(days: 1)),
          isTrue,
        );
      });
    });

    group('belowShowCap', () {
      test('returns true when trigger has never been shown', () async {
        expect(await store.belowShowCap('tenure'), isTrue);
      });

      test('returns true after 1 and 2 shows (cap is 3)', () async {
        await store.markShown('tenure');
        expect(await store.belowShowCap('tenure'), isTrue);
        await store.markShown('tenure');
        expect(await store.belowShowCap('tenure'), isTrue);
      });

      test('returns false after 3 shows', () async {
        await store.markShown('tenure');
        await store.markShown('tenure');
        await store.markShown('tenure');
        expect(await store.belowShowCap('tenure'), isFalse);
      });

      test('cap is per-trigger — capping one id leaves others open', () async {
        await store.markShown('tenure');
        await store.markShown('tenure');
        await store.markShown('tenure');
        expect(await store.belowShowCap('other'), isTrue);
      });

      test('returns true after clear()', () async {
        await store.markShown('tenure');
        await store.markShown('tenure');
        await store.markShown('tenure');
        await store.clear();
        expect(await store.belowShowCap('tenure'), isTrue);
      });
    });

    group('withinGlobalCap', () {
      test('returns true initially', () async {
        expect(await store.withinGlobalCap(), isTrue);
      });

      test(
        'returns false after markShown called once (sessionCap = 1)',
        () async {
          await store.markShown('multi_currency');
          expect(await store.withinGlobalCap(), isFalse);
        },
      );
    });

    group('clear', () {
      test('wipes all conversion_ keys and resets session counter', () async {
        await store.markShown('multi_currency');
        await store.markShown('tenure');

        // Verify keys exist
        final prefs = await SharedPreferences.getInstance();
        expect(
          prefs.getKeys().where((k) => k.startsWith('conversion_')),
          isNotEmpty,
        );

        await store.clear();

        expect(
          prefs.getKeys().where((k) => k.startsWith('conversion_')),
          isEmpty,
        );
        // session counter reset — global cap should be open again
        expect(await store.withinGlobalCap(), isTrue);
      });

      test('does not affect non-conversion keys', () async {
        final prefs = await SharedPreferences.getInstance();
        await prefs.setString('other_key', 'value');
        await store.markShown('multi_currency');

        await store.clear();

        expect(prefs.getString('other_key'), 'value');
      });
    });
  });
}
