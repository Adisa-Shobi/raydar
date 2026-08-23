import 'dart:convert';

import 'package:raydar_mobile/core/models/models.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// Persists the last sender-discovery result so the settings entry can open
/// on cached tiles instead of re-running an expensive, rate-limited scan on
/// every visit. Also tracks the active `Retry-After` deadline so a rescan
/// isn't even attempted inside the cooldown.
class DiscoveryCacheStore {
  DiscoveryCacheStore(this._prefs);

  final SharedPreferences _prefs;

  static const String _candidatesKey = 'discovery_candidates';
  static const String _discoveredAtKey = 'discovery_discovered_at';
  static const String _retryAfterUntilKey = 'discovery_retry_after_until';

  List<SenderCandidate> getCandidates() {
    final raw = _prefs.getString(_candidatesKey);
    if (raw == null) return const [];
    try {
      final list = jsonDecode(raw) as List<dynamic>;
      return list
          .map((e) => SenderCandidate.fromJson(e as Map<String, dynamic>))
          .toList();
    } catch (_) {
      return const [];
    }
  }

  // Stored as UTC — avoids DST/timezone drift between write and read.
  DateTime? getDiscoveredAt() {
    final raw = _prefs.getString(_discoveredAtKey);
    return raw == null ? null : DateTime.tryParse(raw)?.toLocal();
  }

  Future<void> saveCandidates(List<SenderCandidate> candidates) async {
    await Future.wait([
      _prefs.setString(
        _candidatesKey,
        jsonEncode(candidates.map((c) => c.toJson()).toList()),
      ),
      _prefs.setString(
        _discoveredAtKey,
        DateTime.now().toUtc().toIso8601String(),
      ),
    ]);
  }

  DateTime? getRetryAfterUntil() {
    final raw = _prefs.getString(_retryAfterUntilKey);
    return raw == null ? null : DateTime.tryParse(raw)?.toLocal();
  }

  Future<void> saveRetryAfterUntil(DateTime until) {
    return _prefs.setString(
      _retryAfterUntilKey,
      until.toUtc().toIso8601String(),
    );
  }

  /// Clears cached discovery state. Call on logout — SharedPreferences
  /// survives SecureStorageService.clearAll and must not bleed across users.
  Future<void> clear() async {
    await Future.wait([
      _prefs.remove(_candidatesKey),
      _prefs.remove(_discoveredAtKey),
      _prefs.remove(_retryAfterUntilKey),
    ]);
  }
}
