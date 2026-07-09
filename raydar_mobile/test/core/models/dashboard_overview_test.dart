import 'package:decimal/decimal.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/models.dart';

void main() {
  group('MonthSpending.fromJson', () {
    test('parses valid JSON', () {
      final json = {
        'total': '1245.67',
        'currency': 'USD',
        'currency_symbol': '\$',
        'decimal_places': 2,
      };

      final ms = MonthSpending.fromJson(json);

      expect(ms.total, Decimal.parse('1245.67'));
      expect(ms.currency, 'USD');
      expect(ms.currencySymbol, '\$');
      expect(ms.decimalPlaces, 2);
    });

    test('falls back to currency code when symbol missing', () {
      final json = {'total': '0', 'currency': 'KES'};

      final ms = MonthSpending.fromJson(json);

      expect(ms.currencySymbol, 'KES');
      expect(ms.decimalPlaces, 2); // default
    });
  });

  group('CategoryBreakdown.fromJson', () {
    test('parses valid JSON', () {
      final json = {
        'category': 'Food & Drink',
        'amount': '420.50',
        'percentage': 33.7,
        'currency': 'USD',
        'currency_symbol': '\$',
        'decimal_places': 2,
      };

      final cb = CategoryBreakdown.fromJson(json);

      expect(cb.category, 'Food & Drink');
      expect(cb.amount, Decimal.parse('420.50'));
      expect(cb.percentage, 33.7);
      expect(cb.currencySymbol, '\$');
      expect(cb.decimalPlaces, 2);
    });
  });

  group('DashboardOverview.fromJson', () {
    test('parses full response', () {
      final json = {
        'current_month_spending': {
          'total': '1245.67',
          'currency': 'USD',
          'currency_symbol': '\$',
          'decimal_places': 2,
        },
        'previous_month_spending': {
          'total': '1112.21',
          'currency': 'USD',
          'currency_symbol': '\$',
          'decimal_places': 2,
        },
        'month_over_month_change_percent': 12.0,
        'category_breakdown': [
          {
            'category': 'Food & Drink',
            'amount': '420.50',
            'percentage': 33.7,
            'currency': 'USD',
            'currency_symbol': '\$',
            'decimal_places': 2,
          },
        ],
        'recent_transactions': [
          {
            'id': 'txn-1',
            'merchant_name': 'Starbucks',
            'category': 'Food & Drink',
            'amount': '5.45',
            'original_currency': 'USD',
            'confidence_score': 0.95,
            'transaction_date': '2026-03-25T10:30:00Z',
            'review_status': 'approved',
            'decimal_places': 2,
          },
        ],
      };

      final overview = DashboardOverview.fromJson(json);

      expect(overview.currentMonthSpending.total, Decimal.parse('1245.67'));
      expect(overview.previousMonthSpending.total, Decimal.parse('1112.21'));
      expect(overview.monthOverMonthChangePercent, 12.0);
      expect(overview.categoryBreakdown, hasLength(1));
      expect(overview.categoryBreakdown.first.category, 'Food & Drink');
      expect(overview.recentTransactions, hasLength(1));
      expect(overview.recentTransactions.first.id, 'txn-1');
    });

    test('parses empty lists', () {
      final json = {
        'current_month_spending': {
          'total': '0',
          'currency': 'USD',
          'currency_symbol': '\$',
        },
        'previous_month_spending': {
          'total': '0',
          'currency': 'USD',
          'currency_symbol': '\$',
        },
        'month_over_month_change_percent': 0,
        'category_breakdown': <dynamic>[],
        'recent_transactions': <dynamic>[],
      };

      final overview = DashboardOverview.fromJson(json);

      expect(overview.categoryBreakdown, isEmpty);
      expect(overview.recentTransactions, isEmpty);
    });
  });
}
