import 'package:decimal/decimal.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/config/app_config.dart';
import 'package:raydar_mobile/core/models/dashboard_overview.dart';
import 'package:raydar_mobile/core/native/native_config.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:shared_preferences_platform_interface/shared_preferences_platform_interface.dart';

MonthSpending _spending(String currency) => MonthSpending(
  total: Decimal.parse('100'),
  currency: currency,
  currencySymbol: currency,
);

CategoryBreakdown _category(String name, String amount) => CategoryBreakdown(
  category: name,
  amount: Decimal.parse(amount),
  percentage: 10,
  currency: 'KES',
  currencySymbol: 'KSh',
);

DashboardOverview _overview({
  String currency = 'KES',
  List<CategoryBreakdown> categories = const [],
}) => DashboardOverview(
  currentMonthSpending: _spending(currency),
  previousMonthSpending: _spending(currency),
  monthOverMonthChangePercent: 0,
  categoryBreakdown: categories,
  recentTransactions: const [],
);

void main() {
  late InMemorySharedPreferencesStore store;
  late NativeConfig config;

  setUp(() async {
    // The real SharedPreferences implementation over an in-memory store, so
    // the keys asserted below are exactly what reaches NSUserDefaults.
    store = InMemorySharedPreferencesStore.empty();
    SharedPreferencesStorePlatform.instance = store;
    config = NativeConfig(await SharedPreferences.getInstance());
  });

  test(
    'keys reach the platform store under the flutter. prefix Swift reads',
    () async {
      await config.publishBaseUrl();
      await config.publishFromOverview(
        _overview(categories: [_category('Food', '10')]),
      );

      // If SharedPreferences ever stops prefixing, this fails and the Swift
      // side (Uploader.swift / TopCategoriesProvider.swift) must change with it.
      expect(await store.getAll(), {
        'flutter.raydar_api_base_url': AppConfig.baseUrl,
        'flutter.raydar_currency_code': 'KES',
        'flutter.raydar_top_categories': ['Food'],
      });
    },
  );

  test('categories are published ranked by spend, highest first', () async {
    await config.publishFromOverview(
      _overview(
        categories: [
          _category('Transport', '20'),
          _category('Food', '90'),
          _category('Bills', '50'),
        ],
      ),
    );

    expect((await store.getAll())['flutter.raydar_top_categories'], [
      'Food',
      'Bills',
      'Transport',
    ]);
  });
}
