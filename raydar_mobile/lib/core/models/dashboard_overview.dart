import 'package:decimal/decimal.dart';
import 'package:raydar_mobile/core/models/transaction.dart';

class MonthSpending {
  const MonthSpending({
    required this.total,
    required this.currency,
    required this.currencySymbol,
    this.decimalPlaces = 2,
  });

  final Decimal total;
  final String currency;
  final String currencySymbol;
  final int decimalPlaces;

  factory MonthSpending.fromJson(Map<String, dynamic> json) {
    return MonthSpending(
      total: Decimal.parse(json['total'] as String),
      currency: json['currency'] as String,
      currencySymbol:
          json['currency_symbol'] as String? ?? json['currency'] as String,
      decimalPlaces: json['decimal_places'] as int? ?? 2,
    );
  }
}

class CategoryBreakdown {
  const CategoryBreakdown({
    required this.category,
    required this.amount,
    required this.percentage,
    required this.currency,
    required this.currencySymbol,
    this.decimalPlaces = 2,
  });

  final String category;
  final Decimal amount;
  final double percentage;
  final String currency;
  final String currencySymbol;
  final int decimalPlaces;

  factory CategoryBreakdown.fromJson(Map<String, dynamic> json) {
    return CategoryBreakdown(
      category: json['category'] as String,
      amount: Decimal.parse(json['amount'] as String),
      percentage: (json['percentage'] as num).toDouble(),
      currency: json['currency'] as String,
      currencySymbol:
          json['currency_symbol'] as String? ?? json['currency'] as String,
      decimalPlaces: json['decimal_places'] as int? ?? 2,
    );
  }
}

class DashboardOverview {
  const DashboardOverview({
    required this.currentMonthSpending,
    required this.previousMonthSpending,
    required this.monthOverMonthChangePercent,
    required this.categoryBreakdown,
    required this.recentTransactions,
    this.pendingReviewCount = 0,
  });

  final MonthSpending currentMonthSpending;
  final MonthSpending previousMonthSpending;
  final double monthOverMonthChangePercent;
  final List<CategoryBreakdown> categoryBreakdown;
  final List<Transaction> recentTransactions;
  final int pendingReviewCount;

  factory DashboardOverview.fromJson(Map<String, dynamic> json) {
    return DashboardOverview(
      currentMonthSpending: MonthSpending.fromJson(
        json['current_month_spending'] as Map<String, dynamic>,
      ),
      previousMonthSpending: MonthSpending.fromJson(
        json['previous_month_spending'] as Map<String, dynamic>,
      ),
      monthOverMonthChangePercent:
          (json['month_over_month_change_percent'] as num).toDouble(),
      categoryBreakdown: (json['category_breakdown'] as List<dynamic>)
          .map((e) => CategoryBreakdown.fromJson(e as Map<String, dynamic>))
          .toList(),
      recentTransactions: (json['recent_transactions'] as List<dynamic>)
          .map((e) => Transaction.fromJson(e as Map<String, dynamic>))
          .toList(),
      pendingReviewCount: json['pending_review_count'] as int? ?? 0,
    );
  }
}
