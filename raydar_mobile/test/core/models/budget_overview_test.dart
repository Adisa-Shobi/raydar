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
        'expected_mtd': '1234.56',
        'actual_mtd': '1080.00',
        'days_left': 12,
        'currency': 'USD',
        'baseline_available': true,
      };

      final overview = BudgetOverview.fromJson(json);

      expect(overview.status, BudgetStatus.onTrack);
      expect(overview.paceRatio, 0.87);
      expect(overview.expectedMtd, Decimal.parse('1234.56'));
      expect(overview.actualMtd, Decimal.parse('1080.00'));
      expect(overview.daysLeft, 12);
      expect(overview.currency, 'USD');
      expect(overview.baselineAvailable, true);
    });

    test('parses building_baseline response', () {
      final json = {
        'status': 'building_baseline',
        'pace_ratio': 0.0,
        'expected_mtd': '0.00',
        'actual_mtd': '0.00',
        'days_left': 30,
        'currency': 'USD',
        'baseline_available': false,
      };

      final overview = BudgetOverview.fromJson(json);

      expect(overview.status, BudgetStatus.buildingBaseline);
      expect(overview.baselineAvailable, false);
    });
  });
}
