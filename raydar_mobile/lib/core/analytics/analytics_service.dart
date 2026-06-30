abstract class AnalyticsService {
  Future<void> track(String eventName, [Map<String, Object>? properties]);
  Future<void> identify(String userId);

  /// Sets contextual key-value pairs (e.g., for crashlytics or global analytics).
  Future<void> setContext(String key, String value);
  Future<void> setProperty(String key, Object? value);
  Future<void> reset();
}
