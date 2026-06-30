import 'package:shared_preferences/shared_preferences.dart';

class ConversionPromptStore {
  ConversionPromptStore(this._prefs);

  final SharedPreferences _prefs;

  static const Duration _defaultCooldown = Duration(days: 14);
  static const Duration _defaultSnoozeDuration = Duration(days: 3);
  static const int _defaultShowCap = 3;
  static const String _namespace = 'conversion_';
  static const String _shownPrefix = '${_namespace}shown_';
  static const String _countPrefix = '${_namespace}count_';
  static const String _snoozePrefix = '${_namespace}snooze_';

  // In-memory session cap: resets each cold start.
  int _sessionPromptCount = 0;
  static const int _sessionCap = 1;

  /// True if [triggerId] can show (not snoozed and not within cooldown window).
  Future<bool> canShow(String triggerId, {Duration? cooldown}) async {
    final snoozeRaw = _prefs.getString(_snoozePrefix + triggerId);
    if (snoozeRaw != null) {
      final until = DateTime.tryParse(snoozeRaw);
      if (until != null && DateTime.now().isBefore(until)) return false;
    }
    final shownRaw = _prefs.getString(_shownPrefix + triggerId);
    if (shownRaw == null) return true;
    final last = DateTime.tryParse(shownRaw);
    if (last == null) return true;
    return DateTime.now().difference(last) >= (cooldown ?? _defaultCooldown);
  }

  /// Snoozes [triggerId] for [duration] (default 3 days). Does not count as a
  /// show — the lifetime cap and session cap are unaffected.
  Future<void> snooze(
    String triggerId, {
    Duration duration = _defaultSnoozeDuration,
  }) async {
    await _prefs.setString(
      _snoozePrefix + triggerId,
      DateTime.now().add(duration).toIso8601String(),
    );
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
