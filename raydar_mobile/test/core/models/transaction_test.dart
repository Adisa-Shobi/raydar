import 'package:decimal/decimal.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/models.dart';

void main() {
  group('Transaction.fromJson', () {
    test('parses valid JSON with all fields', () {
      final json = {
        'id': 'txn-1',
        'merchant_name': 'Starbucks',
        'category': 'Food & Drink',
        'amount': '5.45',
        'original_currency': 'USD',
        'converted_amount': '5.45',
        'converted_currency': 'USD',
        'converted_symbol': '\$',
        'converted_decimal_places': 2,
        'confidence_score': 0.95,
        'transaction_date': '2026-03-25T10:30:00Z',
        'review_status': 'approved',
        'decimal_places': 2,
      };

      final txn = Transaction.fromJson(json);

      expect(txn.id, 'txn-1');
      expect(txn.merchantName, 'Starbucks');
      expect(txn.category, 'Food & Drink');
      expect(txn.amount, Decimal.parse('5.45'));
      expect(txn.originalCurrency, 'USD');
      expect(txn.convertedAmount, Decimal.parse('5.45'));
      expect(txn.convertedCurrency, 'USD');
      expect(txn.convertedSymbol, '\$');
      expect(txn.convertedDecimalPlaces, 2);
      expect(txn.confidenceScore, 0.95);
      expect(txn.reviewStatus, 'approved');
      expect(txn.decimalPlaces, 2);
    });

    test('handles null optional fields', () {
      final json = {
        'id': 'txn-2',
        'category': 'Other',
        'amount': '100',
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

    test('parses new detail fields', () {
      final json = {
        'id': 'txn-4',
        'category': 'Food & Drink',
        'amount': '5000.00',
        'original_currency': 'KES',
        'confidence_score': 0.94,
        'transaction_date': '2023-10-24T19:42:00Z',
        'review_status': 'pending',
        'raw_merchant_name': 'KFC* 39201 WESTLANDS RD',
        'description': 'Dinner with client',
        'payment_method': 'credit',
        'transaction_type': 'debit',
        'is_recurring': false,
        'parsing_method': 'template',
        'subcategory': 'Dining Out',
        'exchange_rate': 129.87,
      };

      final txn = Transaction.fromJson(json);

      expect(txn.rawMerchantName, 'KFC* 39201 WESTLANDS RD');
      expect(txn.description, 'Dinner with client');
      expect(txn.paymentMethod, 'credit');
      expect(txn.transactionType, 'debit');
      expect(txn.isRecurring, isFalse);
      expect(txn.parsingMethod, 'template');
      expect(txn.subcategory, 'Dining Out');
      expect(txn.exchangeRate, 129.87);
    });

    test('new detail fields default to null when missing', () {
      final json = {
        'id': 'txn-5',
        'category': 'Other',
        'amount': '100',
        'original_currency': 'USD',
        'confidence_score': 0.5,
        'transaction_date': '2026-03-25T10:30:00Z',
        'review_status': 'pending',
      };

      final txn = Transaction.fromJson(json);

      expect(txn.rawMerchantName, isNull);
      expect(txn.description, isNull);
      expect(txn.paymentMethod, isNull);
      expect(txn.transactionType, isNull);
      expect(txn.isRecurring, isNull);
      expect(txn.parsingMethod, isNull);
      expect(txn.subcategory, isNull);
      expect(txn.exchangeRate, isNull);
    });

    test('parses whole-number amount strings (JPY-style, no decimals)', () {
      final json = {
        'id': 'txn-3',
        'category': 'Shopping',
        'amount': '100',
        'original_currency': 'JPY',
        'confidence_score': 1,
        'transaction_date': '2026-03-25T10:30:00Z',
        'review_status': 'approved',
        'decimal_places': 0,
      };

      final txn = Transaction.fromJson(json);

      expect(txn.amount, Decimal.fromInt(100));
      expect(txn.confidenceScore, 1.0);
      expect(txn.decimalPlaces, 0);
    });
  });

  group('Transaction.copyWith', () {
    final original = Transaction(
      id: 'txn-1',
      merchantName: 'Original',
      category: 'Food & Drink',
      amount: Decimal.parse('100.00'),
      originalCurrency: 'USD',
      confidenceScore: 0.95,
      transactionDate: DateTime(2023, 10, 24),
      reviewStatus: 'pending',
      description: 'Test',
    );

    test('preserves all fields when no arguments given', () {
      final copy = original.copyWith();
      expect(copy.id, original.id);
      expect(copy.merchantName, original.merchantName);
      expect(copy.category, original.category);
      expect(copy.amount, original.amount);
      expect(copy.description, original.description);
      expect(copy.reviewStatus, original.reviewStatus);
    });

    test('overrides specified non-nullable fields', () {
      final copy = original.copyWith(
        category: 'Shopping',
        amount: Decimal.parse('200.00'),
        reviewStatus: 'corrected',
      );
      expect(copy.category, 'Shopping');
      expect(copy.amount, Decimal.parse('200.00'));
      expect(copy.reviewStatus, 'corrected');
      expect(copy.merchantName, 'Original');
    });

    test('can set nullable fields to a value', () {
      final copy = original.copyWith(
        rawMerchantName: 'RAW NAME',
        exchangeRate: 129.87,
        isRecurring: true,
      );
      expect(copy.rawMerchantName, 'RAW NAME');
      expect(copy.exchangeRate, 129.87);
      expect(copy.isRecurring, isTrue);
    });

    test('can set nullable fields to null', () {
      final withValues = original.copyWith(
        description: 'Has description',
        merchantName: 'Has name',
      );
      final cleared = withValues.copyWith(
        description: null,
        merchantName: null,
      );
      expect(cleared.description, isNull);
      expect(cleared.merchantName, isNull);
    });
  });

  group('Transaction.isMultiCurrency', () {
    test('returns true when currencies differ', () {
      final txn = Transaction(
        id: 't',
        category: 'c',
        amount: Decimal.fromInt(100),
        originalCurrency: 'KES',
        convertedCurrency: 'USD',
        confidenceScore: 0.9,
        transactionDate: DateTime.now(),
        reviewStatus: 'pending',
      );
      expect(txn.isMultiCurrency, isTrue);
    });

    test('returns false when currencies are the same', () {
      final txn = Transaction(
        id: 't',
        category: 'c',
        amount: Decimal.fromInt(100),
        originalCurrency: 'USD',
        convertedCurrency: 'USD',
        confidenceScore: 0.9,
        transactionDate: DateTime.now(),
        reviewStatus: 'pending',
      );
      expect(txn.isMultiCurrency, isFalse);
    });

    test('returns false when convertedCurrency is null', () {
      final txn = Transaction(
        id: 't',
        category: 'c',
        amount: Decimal.fromInt(100),
        originalCurrency: 'USD',
        confidenceScore: 0.9,
        transactionDate: DateTime.now(),
        reviewStatus: 'pending',
      );
      expect(txn.isMultiCurrency, isFalse);
    });
  });

  group('Transaction.displaySymbol / displayDecimalPlaces', () {
    test(
      'uses converted symbol and decimal places when a conversion exists',
      () {
        final txn = Transaction(
          id: 't',
          category: 'c',
          amount: Decimal.fromInt(1000),
          originalCurrency: 'JPY',
          currencySymbol: '¥',
          decimalPlaces: 0,
          convertedAmount: Decimal.parse('11.23'),
          convertedCurrency: 'USD',
          convertedSymbol: '\$',
          convertedDecimalPlaces: 2,
          confidenceScore: 0.9,
          transactionDate: DateTime.now(),
          reviewStatus: 'pending',
        );
        expect(txn.displaySymbol, '\$');
        expect(txn.displayDecimalPlaces, 2);
      },
    );

    test(
      'falls back to original symbol and decimal places without a conversion',
      () {
        final txn = Transaction(
          id: 't',
          category: 'c',
          amount: Decimal.fromInt(1000),
          originalCurrency: 'JPY',
          currencySymbol: '¥',
          decimalPlaces: 0,
          confidenceScore: 0.9,
          transactionDate: DateTime.now(),
          reviewStatus: 'pending',
        );
        expect(txn.displaySymbol, '¥');
        expect(txn.displayDecimalPlaces, 0);
      },
    );

    test(
      'falls back to converted currency code when convertedSymbol is missing',
      () {
        final txn = Transaction(
          id: 't',
          category: 'c',
          amount: Decimal.fromInt(1000),
          originalCurrency: 'JPY',
          currencySymbol: '¥',
          decimalPlaces: 0,
          convertedAmount: Decimal.parse('11.23'),
          convertedCurrency: 'USD',
          confidenceScore: 0.9,
          transactionDate: DateTime.now(),
          reviewStatus: 'pending',
        );
        expect(txn.displaySymbol, 'USD');
        expect(txn.displayDecimalPlaces, 0);
      },
    );
  });

  group('ConfidenceLevel.fromScore', () {
    test('returns high for score >= 0.95', () {
      expect(ConfidenceLevel.fromScore(0.95), ConfidenceLevel.high);
      expect(ConfidenceLevel.fromScore(1.0), ConfidenceLevel.high);
    });

    test('returns medium for score >= 0.70 and < 0.95', () {
      expect(ConfidenceLevel.fromScore(0.70), ConfidenceLevel.medium);
      expect(ConfidenceLevel.fromScore(0.94), ConfidenceLevel.medium);
    });

    test('returns low for score < 0.70', () {
      expect(ConfidenceLevel.fromScore(0.69), ConfidenceLevel.low);
      expect(ConfidenceLevel.fromScore(0.0), ConfidenceLevel.low);
    });
  });

  group('snakeCaseToTitleCase', () {
    test('converts snake_case to Title Case', () {
      expect(snakeCaseToTitleCase('bank_transfer'), 'Bank Transfer');
      expect(snakeCaseToTitleCase('credit'), 'Credit');
    });

    test('returns --- for null or empty', () {
      expect(snakeCaseToTitleCase(null), '---');
      expect(snakeCaseToTitleCase(''), '---');
    });
  });
}
