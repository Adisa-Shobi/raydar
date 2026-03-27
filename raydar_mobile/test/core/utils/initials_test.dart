import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/utils/initials.dart';

void main() {
  group('extractInitials', () {
    group('from names', () {
      test('extracts two initials from two-word name', () {
        expect(extractInitials('John Doe'), 'JD');
      });

      test('extracts two initials from multi-word name', () {
        expect(extractInitials('Jane Mary Smith'), 'JM');
      });

      test('extracts first two characters from single-word name', () {
        expect(extractInitials('Chase'), 'CH');
      });

      test('extracts single character from one-char name', () {
        expect(extractInitials('A'), 'A');
      });
    });

    group('from emails', () {
      test('splits on dot separator', () {
        expect(extractInitials('john.doe@example.com'), 'JD');
      });

      test('splits on underscore separator', () {
        expect(extractInitials('john_doe@example.com'), 'JD');
      });

      test('splits on hyphen separator', () {
        expect(extractInitials('john-doe@example.com'), 'JD');
      });

      test('splits on plus separator', () {
        expect(extractInitials('john+doe@example.com'), 'JD');
      });

      test('falls back to first two chars when no separator', () {
        expect(extractInitials('johndoe@example.com'), 'JO');
      });
    });

    group('edge cases', () {
      test('returns ? for empty string', () {
        expect(extractInitials(''), '?');
      });

      test('handles uppercase input', () {
        expect(extractInitials('JOHN.DOE@EXAMPLE.COM'), 'JD');
      });

      test('handles mixed case', () {
        expect(extractInitials('jane.Doe@example.com'), 'JD');
      });
    });
  });
}
