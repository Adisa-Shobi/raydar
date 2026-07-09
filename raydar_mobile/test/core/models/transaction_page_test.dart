import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/models.dart';

void main() {
  group('TransactionPage.fromJson', () {
    test('parses valid JSON with transactions', () {
      final json = {
        'transactions': [
          {
            'id': 'txn-1',
            'merchant_name': 'Starbucks',
            'category': 'Food & Drink',
            'amount': '5.45',
            'original_currency': 'USD',
            'confidence_score': 0.95,
            'transaction_date': '2025-03-01T10:00:00Z',
            'review_status': 'approved',
          },
        ],
        'pagination': {
          'cursor': 'abc123',
          'has_more': true,
          'limit': 50,
          'total': 42,
        },
      };

      final page = TransactionPage.fromJson(json);

      expect(page.transactions.length, 1);
      expect(page.transactions.first.id, 'txn-1');
      expect(page.cursor, 'abc123');
      expect(page.hasMore, isTrue);
      expect(page.limit, 50);
    });

    test('parses empty transactions with null cursor', () {
      final json = {
        'transactions': <dynamic>[],
        'pagination': {
          'cursor': null,
          'has_more': false,
          'limit': 50,
          'total': 0,
        },
      };

      final page = TransactionPage.fromJson(json);

      expect(page.transactions, isEmpty);
      expect(page.cursor, isNull);
      expect(page.hasMore, isFalse);
    });
  });

  group('TransactionCategory.fromJson', () {
    test('parses valid JSON', () {
      final json = {'id': 'cat-1', 'name': 'Food & Drink'};

      final category = TransactionCategory.fromJson(json);

      expect(category.id, 'cat-1');
      expect(category.name, 'Food & Drink');
    });
  });
}
