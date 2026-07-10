import 'package:shared_preferences/shared_preferences.dart';

/// Cadence gate for the dashboard's passive notification-permission
/// reminder. Kept separate from [ConversionPromptStore] — that store's
/// session cap is shared across every Plus upsell prompt, and coupling to
/// it would let this banner steal (or lose) that shared slot.
class NotificationReminderStore {
  NotificationReminderStore(this._prefs);

  final SharedPreferences _prefs;

  static const _snoozeUntilKey = 'notif_reminder_snooze_until';
  static const _dismissCountKey = 'notif_reminder_dismiss_count';
  static const _maxDismissals = 2;
  static const _snoozeDuration = Duration(days: 21);

  Future<bool> shouldShow() async {
    final count = _prefs.getInt(_dismissCountKey) ?? 0;
    if (count >= _maxDismissals) return false;

    final snoozeRaw = _prefs.getString(_snoozeUntilKey);
    if (snoozeRaw == null) return true;
    final until = DateTime.tryParse(snoozeRaw);
    return until == null || DateTime.now().isAfter(until);
  }

  Future<void> dismiss() async {
    final count = (_prefs.getInt(_dismissCountKey) ?? 0) + 1;
    await _prefs.setInt(_dismissCountKey, count);
    await _prefs.setString(
      _snoozeUntilKey,
      DateTime.now().add(_snoozeDuration).toIso8601String(),
    );
  }

  Future<void> clear() async {
    await _prefs.remove(_snoozeUntilKey);
    await _prefs.remove(_dismissCountKey);
  }
}
