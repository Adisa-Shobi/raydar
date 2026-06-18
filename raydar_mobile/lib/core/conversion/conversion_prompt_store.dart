import 'package:shared_preferences/shared_preferences.dart';

class ConversionPromptStore {
  ConversionPromptStore(this._prefs);

  final SharedPreferences _prefs;

  static const Duration _defaultCooldown = Duration(days: 14);
  static const int _defaultShowCap = 3;
  static const String _namespace = 'conversion_';
  static const String _shownPrefix = '${_namespace}shown_';
  static const String _countPrefix = '${_namespace}count_';

  // In-memory session cap: resets each cold start.
  int _sessionPromptCount = 0;
  static const int _sessionCap = 1;

  /// True if [triggerId] can show (not within cooldown window).
  Future<bool> canShow(String triggerId, {Duration? cooldown}) async {
    final key = _shownPrefix + triggerId;
    final raw = _prefs.getString(key);
    if (raw == null) return true;
    final last = DateTime.tryParse(raw);
    if (last == null) return true;
    return DateTime.now().difference(last) >= (cooldown ?? _defaultCooldown);
  }

  /// Records a show. Must be called at display time — dropped prompts must not
  /// burn the cooldown.
  Future<void> markShown(String triggerId) async {
    final countKey = _countPrefix + triggerId;
    final newCount = (_prefs.getInt(countKey) ?? 0) + 1;
    await Future.wait([
      _prefs.setString(
        _shownPrefix + triggerId,
        DateTime.now().toIso8601String(),
      ),
      _prefs.setInt(countKey, newCount),
    ]);
    _sessionPromptCount++;
  }

  /// True if [triggerId] has not yet reached its lifetime show cap.
  Future<bool> belowShowCap(
    String triggerId, {
    int cap = _defaultShowCap,
  }) async => (_prefs.getInt(_countPrefix + triggerId) ?? 0) < cap;

  /// True if the global session cap has not been reached yet.
  Future<bool> withinGlobalCap() async => _sessionPromptCount < _sessionCap;

  /// Clears all conversion prefs. Call on logout — SharedPreferences outlives
  /// the keychain wipe and must be cleared to prevent cross-user bleed.
  Future<void> clear() async {
    final keys = _prefs
        .getKeys()
        .where((k) => k.startsWith(_namespace))
        .toList();
    for (final k in keys) {
      await _prefs.remove(k);
    }
    _sessionPromptCount = 0;
  }
}
