import 'package:decimal/decimal.dart';
import 'package:raydar_mobile/core/models/money_amount.dart';

enum BudgetStatus {
  buildingBaseline,
  onTrack,
  ahead,
  unknown;

  // Resilient string→enum: unrecognized DB values fall to `unknown`, never throw.
  static BudgetStatus fromApi(String? raw) => switch (raw) {
    'building_baseline' => BudgetStatus.buildingBaseline,
    'on_track' => BudgetStatus.onTrack,
    'ahead' => BudgetStatus.ahead,
    _ => BudgetStatus.unknown,
  };
}

/// One day of the trend chart's cumulative actual-vs-expected curves.
/// [actual] is null past today (nothing to plot yet); [expected] is null on
/// every point when there isn't enough history for a baseline.
class BudgetSeriesPoint {
  const BudgetSeriesPoint({required this.day, this.actual, this.expected});

  final int day;
  final Decimal? actual;
  final Decimal? expected;

  factory BudgetSeriesPoint.fromJson(Map<String, dynamic> json) =>
      BudgetSeriesPoint(
        day: json['day'] as int,
        actual: json['actual'] != null
            ? Decimal.parse(json['actual'] as String)
            : null,
        expected: json['expected'] != null
            ? Decimal.parse(json['expected'] as String)
            : null,
      );
}

class BudgetOverview {
  const BudgetOverview({
    required this.status,
    required this.paceRatio,
    required this.expectedMtd,
    required this.actualMtd,
    required this.daysLeft,
    required this.currency,
    required this.baselineAvailable,
    required this.series,
  });

  final BudgetStatus status;
  final double paceRatio;
  final MoneyAmount expectedMtd;
  final MoneyAmount actualMtd;
  final int daysLeft;
  final String currency;
  final bool baselineAvailable;
  final List<BudgetSeriesPoint> series;

  factory BudgetOverview.fromJson(Map<String, dynamic> json) => BudgetOverview(
    status: BudgetStatus.fromApi(json['status'] as String?),
    paceRatio: (json['pace_ratio'] as num).toDouble(),
    expectedMtd: MoneyAmount.fromJson(
      json['expected_mtd'] as Map<String, dynamic>,
    ),
    actualMtd: MoneyAmount.fromJson(json['actual_mtd'] as Map<String, dynamic>),
    daysLeft: json['days_left'] as int,
    currency: json['currency'] as String,
    baselineAvailable: json['baseline_available'] as bool,
    series: (json['series'] as List<dynamic>? ?? [])
        .map((e) => BudgetSeriesPoint.fromJson(e as Map<String, dynamic>))
        .toList(),
  );
}
