import 'package:raydar_mobile/core/analytics/analytics_events.dart';
import 'package:raydar_mobile/core/analytics/analytics_service.dart';
import 'package:raydar_mobile/core/storage/storage_keys.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// Fires `Activation_First_Transaction` the first time any screen (dashboard
/// or the transactions list — whichever the user reaches first) loads a
/// non-empty ledger. Guarded by a persisted flag so repeat loads and the
/// other screen's own call don't re-fire it.
class ActivationTracker {
  ActivationTracker({
    required SharedPreferences prefs,
    required AnalyticsService analytics,
  }) : _prefs = prefs,
       _analytics = analytics;

  final SharedPreferences _prefs;
  final AnalyticsService _analytics;

  Future<void> trackFirstTransactionSeen() async {
    if (_prefs.getBool(StorageKeys.hasSeenFirstTransaction) ?? false) return;
    await _prefs.setBool(StorageKeys.hasSeenFirstTransaction, true);
    await _analytics.track(AnalyticsEvents.activationFirstTransaction);
  }
}
