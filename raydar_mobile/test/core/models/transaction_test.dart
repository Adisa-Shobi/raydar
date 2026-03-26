import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/models.dart';

void main() {
  group('Transaction.fromJson', () {
    test('parses valid JSON with all fields', () {
      final json = {
        'id': 'txn-1',
        'merchant_name': 'Starbucks',
        'category': 'Food & Drink',
        'amount': 5.45,
        'original_currency': 'USD',
        'converted_amount': 5.45,
        'converted_currency': 'USD',
        'confidence_score': 0.95,
        'transaction_date': '2026-03-25T10:30:00Z',
        'review_status': 'approved',
        'decimal_places': 2,
      };

      final txn = Transaction.fromJson(json);

      expect(txn.id, 'txn-1');
      expect(txn.merchantName, 'Starbucks');
      expect(txn.category, 'Food & Drink');
      expect(txn.amount, 5.45);
      expect(txn.originalCurrency, 'USD');
      expect(txn.convertedAmount, 5.45);
      expect(txn.convertedCurrency, 'USD');
      expect(txn.confidenceScore, 0.95);
      expect(txn.reviewStatus, 'approved');
      expect(txn.decimalPlaces, 2);
    });

    test('handles null optional fields', () {
      final json = {
        'id': 'txn-2',
        'category': 'Other',
        'amount': 100,
        'original_currency': 'KES',
        'confidence_score': 0.5,
        'transaction_date': '2026-03-25T10:30:00Z',
        'review_status': 'pending',
      };

      final txn = Transaction.fromJson(json);

      expect(txn.merchantName, isNull);
      expect(txn.convertedAmount, isNull);
      expect(txn.convertedCurrency, isNull);
      expect(txn.decimalPlaces, 2); // default
    });

    test('parses integer amounts as double', () {
      final json = {
        'id': 'txn-3',
        'category': 'Shopping',
        'amount': 100,
        'original_currency': 'JPY',
        'confidence_score': 1,
        'transaction_date': '2026-03-25T10:30:00Z',
        'review_status': 'approved',
        'decimal_places': 0,
      };

      final txn = Transaction.fromJson(json);

      expect(txn.amount, 100.0);
      expect(txn.confidenceScore, 1.0);
      expect(txn.decimalPlaces, 0);
    });
  });
}
