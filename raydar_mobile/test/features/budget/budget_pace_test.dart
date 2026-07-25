import 'package:decimal/decimal.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/features/budget/budget_pace.dart';

MoneyAmount _amount(String amount) => MoneyAmount(
  amount: Decimal.parse(amount),
  currency: 'USD',
  display: '\$$amount',
);

BudgetOverview overviewWith({
  BudgetStatus status = BudgetStatus.onTrack,
  bool baselineAvailable = true,
  String expectedMtd = '100',
  String actualMtd = '100',
}) => BudgetOverview(
  status: status,
  paceRatio: 1,
  expectedMtd: _amount(expectedMtd),
  actualMtd: _amount(actualMtd),
  daysLeft: 10,
  currency: 'USD',
  baselineAvailable: baselineAvailable,
  series: const [],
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

  group('paceHeadline', () {
    test('building has no amount', () {
      final overview = overviewWith(status: BudgetStatus.buildingBaseline);
      expect(
        paceHeadline(BudgetDisplayState.building, overview),
        'Getting to know your spending',
      );
    });

    test('fresh leads with actual spend only, no comparison', () {
      final overview = overviewWith(actualMtd: '42.50');
      expect(
        paceHeadline(BudgetDisplayState.fresh, overview),
        '\$42.50 so far this month',
      );
    });

    test('under typical reads "under", even when status is onTrack', () {
      final overview = overviewWith(expectedMtd: '100', actualMtd: '80');
      expect(
        paceHeadline(BudgetDisplayState.onTrack, overview),
        'About \$20.00 under a typical month',
      );
    });

    test('over typical reads "over", even when status is onTrack', () {
      // onTrack covers ratios up to the ahead threshold, so actual can sit
      // slightly above expected without status flipping to ahead.
      final overview = overviewWith(expectedMtd: '100', actualMtd: '105');
      expect(
        paceHeadline(BudgetDisplayState.onTrack, overview),
        '\$5.00 over a typical month',
      );
    });

    test('exact match reads as on pace', () {
      final overview = overviewWith(expectedMtd: '100', actualMtd: '100');
      expect(
        paceHeadline(BudgetDisplayState.onTrack, overview),
        'Right on pace with a typical month',
      );
    });
  });

  group('paceSubline', () {
    test('building points to needing more history', () {
      final overview = overviewWith(status: BudgetStatus.buildingBaseline);
      expect(
        paceSubline(
          BudgetDisplayState.building,
          overview,
          DateTime(2026, 7, 15),
        ),
        "We'll show how you compare to a typical month once we have a "
        'few weeks of history.',
      );
    });

    test('onTrack states the actual vs typical amounts and the day', () {
      final overview = overviewWith(expectedMtd: '100', actualMtd: '80');
      expect(
        paceSubline(
          BudgetDisplayState.onTrack,
          overview,
          DateTime(2026, 7, 15),
        ),
        "You've spent \$80 of a typical \$100 by day 15.",
      );
    });
  });

  group('paceFreshBanner', () {
    test('names the current month', () {
      expect(
        paceFreshBanner(DateTime(2026, 7, 2)),
        "You're starting July fresh.",
      );
    });
  });
}
