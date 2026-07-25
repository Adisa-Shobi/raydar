import 'package:decimal/decimal.dart';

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

class BudgetOverview {
  const BudgetOverview({
    required this.status,
    required this.paceRatio,
    required this.expectedMtd,
    required this.actualMtd,
    required this.daysLeft,
    required this.currency,
    required this.baselineAvailable,
  });

  final BudgetStatus status;
  final double paceRatio;
  final Decimal expectedMtd;
  final Decimal actualMtd;
  final int daysLeft;
  final String currency;
  final bool baselineAvailable;

  factory BudgetOverview.fromJson(Map<String, dynamic> json) => BudgetOverview(
    status: BudgetStatus.fromApi(json['status'] as String?),
    paceRatio: (json['pace_ratio'] as num).toDouble(),
    expectedMtd: Decimal.parse(json['expected_mtd'] as String),
    actualMtd: Decimal.parse(json['actual_mtd'] as String),
    daysLeft: json['days_left'] as int,
    currency: json['currency'] as String,
    baselineAvailable: json['baseline_available'] as bool,
  );
}
