import 'package:raydar_mobile/core/config/app_config.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/models/dashboard_overview.dart';
import 'package:raydar_mobile/core/native/pending_spend_drain_service.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// Everything native that belongs to the signed-in user. Every logout path
/// calls this one function so a new path can't forget half the job.
Future<void> clearNativeUserState() async {
  await clearNativePendingQueue();
  await sl<NativeConfig>().clearUserValues();
}

/// Publishes values the iOS intent reads. SharedPreferences prefixes keys with `flutter.`.
class NativeConfig {
  NativeConfig(this._prefs);

  final SharedPreferences _prefs;

  static const String baseUrlKey = 'raydar_api_base_url';
  static const String currencyKey = 'raydar_currency_code';
  static const String topCategoriesKey = 'raydar_top_categories';

  /// Call at startup, before anything can log a spend — without this the
  /// intent falls back to a compiled-in host that is right for no flavour in
  /// particular.
  Future<void> publishBaseUrl() =>
      _prefs.setString(baseUrlKey, AppConfig.baseUrl);

  /// Per-account values only; the base URL is per-flavour and stays.
  Future<void> clearUserValues() async {
    await _prefs.remove(currencyKey);
    await _prefs.remove(topCategoriesKey);
  }

  /// The account's currency as last published, for screens that need it before
  /// a dashboard overview has loaded.
  String? get currency => _prefs.getString(currencyKey);

  /// Call whenever a dashboard overview lands — it carries the account's real
  /// currency and its categories, which we rank by spend so the Shortcut's
  /// category picker offers the ones actually used.
  Future<void> publishFromOverview(DashboardOverview overview) async {
    await _prefs.setString(currencyKey, overview.currentMonthSpending.currency);
    final ranked = [...overview.categoryBreakdown]
      ..sort((a, b) => b.amount.compareTo(a.amount));
    await _prefs.setStringList(
      topCategoriesKey,
      ranked.map((c) => c.category).toList(),
    );
  }
}
