import 'package:decimal/decimal.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/features/budget/budget_pace.dart';

BudgetOverview overviewWith({
  BudgetStatus status = BudgetStatus.onTrack,
  bool baselineAvailable = true,
}) => BudgetOverview(
  status: status,
  paceRatio: 1,
  expectedMtd: Decimal.parse('100'),
  actualMtd: Decimal.parse('100'),
  daysLeft: 10,
  currency: 'USD',
  baselineAvailable: baselineAvailable,
);

void main() {
  group('resolveBudgetDisplayState', () {
    test('building when status is buildingBaseline', () {
      final overview = overviewWith(status: BudgetStatus.buildingBaseline);
      expect(
        resolveBudgetDisplayState(overview, DateTime(2026, 7, 15)),
        BudgetDisplayState.building,
      );
    });

    test('building when status is unknown', () {
      final overview = overviewWith(status: BudgetStatus.unknown);
      expect(
        resolveBudgetDisplayState(overview, DateTime(2026, 7, 15)),
        BudgetDisplayState.building,
      );
    });

    test('building when baseline is unavailable, regardless of status', () {
      final overview = overviewWith(
        status: BudgetStatus.onTrack,
        baselineAvailable: false,
      );
      expect(
        resolveBudgetDisplayState(overview, DateTime(2026, 7, 15)),
        BudgetDisplayState.building,
      );
    });

    test('fresh on days 1-3 of the month, even if status is ahead', () {
      final overview = overviewWith(status: BudgetStatus.ahead);
      expect(
        resolveBudgetDisplayState(overview, DateTime(2026, 7, 1)),
        BudgetDisplayState.fresh,
      );
      expect(
        resolveBudgetDisplayState(overview, DateTime(2026, 7, 3)),
        BudgetDisplayState.fresh,
      );
    });

    test('onTrack after day 3 when status is onTrack', () {
      final overview = overviewWith(status: BudgetStatus.onTrack);
      expect(
        resolveBudgetDisplayState(overview, DateTime(2026, 7, 4)),
        BudgetDisplayState.onTrack,
      );
    });

    test('ahead after day 3 when status is ahead', () {
      final overview = overviewWith(status: BudgetStatus.ahead);
      expect(
        resolveBudgetDisplayState(overview, DateTime(2026, 7, 4)),
        BudgetDisplayState.ahead,
      );
    });
  });
}
