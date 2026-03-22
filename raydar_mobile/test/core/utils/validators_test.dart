import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/utils/validators.dart';

void main() {
  group('Validators.isValidEmail', () {
    test('returns true for valid emails', () {
      expect(Validators.isValidEmail('user@example.com'), isTrue);
      expect(Validators.isValidEmail('a@b.co'), isTrue);
      expect(Validators.isValidEmail('user+tag@domain.org'), isTrue);
    });

    test('returns false for empty string', () {
      expect(Validators.isValidEmail(''), isFalse);
    });

    test('returns false when missing @', () {
      expect(Validators.isValidEmail('userexample.com'), isFalse);
    });

    test('returns false when missing domain', () {
      expect(Validators.isValidEmail('user@'), isFalse);
    });

    test('returns false when missing TLD', () {
      expect(Validators.isValidEmail('user@domain'), isFalse);
    });

    test('returns false when containing spaces', () {
      expect(Validators.isValidEmail('user @example.com'), isFalse);
      expect(Validators.isValidEmail('user@ example.com'), isFalse);
    });
  });
}
