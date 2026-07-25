import 'package:decimal/decimal.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/models.dart';

void main() {
  group('BudgetStatus.fromApi', () {
    test('maps known values', () {
      expect(
        BudgetStatus.fromApi('building_baseline'),
        BudgetStatus.buildingBaseline,
      );
      expect(BudgetStatus.fromApi('on_track'), BudgetStatus.onTrack);
      expect(BudgetStatus.fromApi('ahead'), BudgetStatus.ahead);
    });

    test('falls back to unknown for unrecognized or null values', () {
      expect(BudgetStatus.fromApi('some_future_status'), BudgetStatus.unknown);
      expect(BudgetStatus.fromApi(null), BudgetStatus.unknown);
    });
  });

  group('BudgetOverview.fromJson', () {
    test('parses full response', () {
      final json = {
        'status': 'on_track',
        'pace_ratio': 0.87,
        'expected_mtd': {
          'amount': '1234.56',
          'currency': 'USD',
          'display': r'$1,234.56',
        },
        'actual_mtd': {
          'amount': '1080.00',
          'currency': 'USD',
          'display': r'$1,080.00',
        },
        'days_left': 12,
        'currency': 'USD',
        'baseline_available': true,
        'series': [
          {'day': 1, 'actual': '40.00', 'expected': '35.00'},
          {'day': 2, 'actual': null, 'expected': '70.00'},
        ],
      };

      final overview = BudgetOverview.fromJson(json);

      expect(overview.status, BudgetStatus.onTrack);
      expect(overview.paceRatio, 0.87);
      expect(overview.expectedMtd.amount, Decimal.parse('1234.56'));
      expect(overview.expectedMtd.display, r'$1,234.56');
      expect(overview.actualMtd.amount, Decimal.parse('1080.00'));
      expect(overview.daysLeft, 12);
      expect(overview.currency, 'USD');
      expect(overview.baselineAvailable, true);
      expect(overview.series, hasLength(2));
      expect(overview.series[0].day, 1);
      expect(overview.series[0].actual, Decimal.parse('40.00'));
      expect(overview.series[0].expected, Decimal.parse('35.00'));
      expect(overview.series[1].actual, isNull);
      expect(overview.series[1].expected, Decimal.parse('70.00'));
    });

    test('parses building_baseline response with no expected curve', () {
      final json = {
        'status': 'building_baseline',
        'pace_ratio': 0.0,
        'expected_mtd': {
          'amount': '0.00',
          'currency': 'USD',
          'display': r'$0.00',
        },
        'actual_mtd': {
          'amount': '0.00',
          'currency': 'USD',
          'display': r'$0.00',
        },
        'days_left': 30,
        'currency': 'USD',
        'baseline_available': false,
        'series': [
          {'day': 1, 'actual': '10.00'},
        ],
      };

      final overview = BudgetOverview.fromJson(json);

      expect(overview.status, BudgetStatus.buildingBaseline);
      expect(overview.baselineAvailable, false);
      expect(overview.series[0].expected, isNull);
    });
  });
}
