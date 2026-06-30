import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/features/lock/utils/duration_format.dart';

void main() {
  group('formatLockoutRemaining', () {
    test('under a minute → seconds', () {
      expect(formatLockoutRemaining(const Duration(seconds: 45)), '45s');
    });

    test('exact minutes drop the seconds', () {
      expect(formatLockoutRemaining(const Duration(minutes: 5)), '5m');
    });

    test('minutes with a remainder show seconds', () {
      expect(
        formatLockoutRemaining(const Duration(minutes: 5, seconds: 30)),
        '5m 30s',
      );
    });

    test('exact hours drop the minutes', () {
      expect(formatLockoutRemaining(const Duration(hours: 1)), '1h');
    });

    test('hours with a remainder show minutes', () {
      expect(
        formatLockoutRemaining(const Duration(hours: 1, minutes: 2)),
        '1h 2m',
      );
    });
  });
}
