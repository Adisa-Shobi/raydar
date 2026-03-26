import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/utils/currency_formatter.dart';

void main() {
  group('formatCurrency', () {
    test('formats with dollar symbol and 2 decimals', () {
      expect(formatCurrency(1245.67, symbol: '\$'), '\$1,245.67');
    });

    test('formats zero', () {
      expect(formatCurrency(0, symbol: '\$'), '\$0.00');
    });

    test('formats with custom symbol', () {
      expect(formatCurrency(82.10, symbol: 'KSh'), 'KSh82.10');
    });

    test('respects decimalDigits override', () {
      expect(formatCurrency(1000, symbol: '¥', decimalDigits: 0), '¥1,000');
    });

    test('formats large amounts with commas', () {
      expect(formatCurrency(1234567.89, symbol: '\$'), '\$1,234,567.89');
    });
  });
}
