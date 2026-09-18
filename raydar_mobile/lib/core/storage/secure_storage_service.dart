import 'dart:convert';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import 'storage_keys.dart';

/// Immutable PIN verifier, persisted as a single JSON value (atomic write).
class PinData {
  const PinData({
    required this.hash,
    required this.salt,
    required this.iterations,
  });

  /// base64 PBKDF2 output.
  final String hash;

  /// base64 salt.
  final String salt;

  /// PBKDF2 iteration count the [hash] was derived with.
  final int iterations;

  String _encode() =>
      jsonEncode({'hash': hash, 'salt': salt, 'iterations': iterations});

  static PinData? _tryDecode(String raw) {
    try {
      final map = jsonDecode(raw) as Map<String, dynamic>;
      final hash = map['hash'] as String?;
      final salt = map['salt'] as String?;
      final iterations = map['iterations'] as int?;
      if (hash == null || salt == null || iterations == null) return null;
      return PinData(hash: hash, salt: salt, iterations: iterations);
    } catch (_) {
      return null;
    }
  }
}

class SecureStorageService {
  SecureStorageService()
    : _storage = const FlutterSecureStorage(
        aOptions: AndroidOptions(encryptedSharedPreferences: true),
        iOptions: IOSOptions(accessibility: KeychainAccessibility.first_unlock),
      );

  final FlutterSecureStorage _storage;

  Future<void>? _migration;

  /// Set by the first clear: a wipe invalidates everything the migration read
  /// before it, and leaves nothing to migrate afterwards.
  bool _cleared = false;

  /// The accessibility items were written under before first_unlock. Deletes
  /// carry kSecAttrAccessible, so clearing has to ask for this one too.
  static const _legacyIOptions = IOSOptions(
    accessibility: KeychainAccessibility.unlocked,
  );

  // Rewrites items under the new accessibility so they read back before the
  // device is unlocked. Best-effort: clearing no longer depends on it.
  Future<void> _ensureAccessibilityMigrated() {
    return _migration ??= () async {
      bool failed = false;
      for (final key in StorageKeys.all) {
        try {
          final value = await _storage.read(key: key);
          if (_cleared) return;
          if (value != null) {
            await _storage.write(key: key, value: value);
          }
        } catch (_) {
          failed = true;
        }
      }
      if (failed) _migration = null;
    }();
  }

  /// Stops the migration writing back values it read before this clear, then
  /// retires it so a later read cannot start a pass behind the logout.
  Future<void> _haltMigration() async {
    _cleared = true;
    await _migration; // Never throws: the loop catches per key.
    _migration = Future.value();
  }

  /// Clearing must not depend on the migration having run, so every delete
  /// asks for the old accessibility as well as the current one.
  Future<void> _delete(String key) async {
    await _storage.delete(key: key);
    await _storage.delete(key: key, iOptions: _legacyIOptions);
  }

  // ── Tokens ──

  Future<void> saveTokens({
    required String accessToken,
    required String refreshToken,
  }) async {
    await Future.wait([
      _storage.write(key: StorageKeys.accessToken, value: accessToken),
      _storage.write(key: StorageKeys.refreshToken, value: refreshToken),
    ]);
  }

  Future<String?> getAccessToken() async {
    await _ensureAccessibilityMigrated();
    return _storage.read(key: StorageKeys.accessToken);
  }

  Future<String?> getRefreshToken() async {
    await _ensureAccessibilityMigrated();
    return _storage.read(key: StorageKeys.refreshToken);
  }

  Future<void> clearTokens() async {
    await _haltMigration();
    await Future.wait([
      _delete(StorageKeys.accessToken),
      _delete(StorageKeys.refreshToken),
    ]);
  }

  // ── User info ──
  // createdAt lives here with the rest of the user record by design: cold start
  // rehydrates User from these keys (no /me fetch), and clearAll() on logout
  // prevents cross-user tenure bleed that SharedPreferences would not avoid.

  Future<void> saveUserInfo({
    required String userId,
    String? name,
    required String email,
    required String provider,
    required bool emailVerified,
    required bool onboardingComplete,
    required bool hasPassword,
    required String notificationTopic,
    String? createdAt,
  }) async {
    await Future.wait([
      _storage.write(key: StorageKeys.userId, value: userId),
      if (name != null && name.isNotEmpty)
        _storage.write(key: StorageKeys.userName, value: name)
      else
        _delete(StorageKeys.userName),
      _storage.write(key: StorageKeys.userEmail, value: email),
      _storage.write(key: StorageKeys.userProvider, value: provider),
      _storage.write(
        key: StorageKeys.emailVerified,
        value: emailVerified.toString(),
      ),
      _storage.write(
        key: StorageKeys.onboardingComplete,
        value: onboardingComplete.toString(),
      ),
      _storage.write(
        key: StorageKeys.hasPassword,
        value: hasPassword.toString(),
      ),
      _storage.write(
        key: StorageKeys.notificationTopic,
        value: notificationTopic,
      ),
      if (createdAt != null)
        _storage.write(key: StorageKeys.userCreatedAt, value: createdAt),
    ]);
  }

  Future<bool> getHasPassword() async {
    final value = await _storage.read(key: StorageKeys.hasPassword);
    return value == 'true';
  }

  Future<String?> getUserCreatedAt() =>
      _storage.read(key: StorageKeys.userCreatedAt);

  Future<String?> getUserId() => _storage.read(key: StorageKeys.userId);

  Future<String?> getUserEmail() => _storage.read(key: StorageKeys.userEmail);

  Future<String?> getUserName() => _storage.read(key: StorageKeys.userName);

  Future<String?> getUserProvider() =>
      _storage.read(key: StorageKeys.userProvider);

  Future<bool> getEmailVerified() async {
    final value = await _storage.read(key: StorageKeys.emailVerified);
    return value == 'true';
  }

  Future<bool> getOnboardingComplete() async {
    final value = await _storage.read(key: StorageKeys.onboardingComplete);
    return value == 'true';
  }

  Future<void> setOnboardingComplete() async {
    await _storage.write(key: StorageKeys.onboardingComplete, value: 'true');
  }

  Future<String?> getNotificationTopic() =>
      _storage.read(key: StorageKeys.notificationTopic);

  // ── Session ──

  Future<bool> hasValidSession() async {
    final token = await getRefreshToken();
    return token != null;
  }

  // ── PIN / biometric ──

  /// Persist the PIN verifier as a single JSON value so the write is atomic
  /// (no partial hash-without-salt state to roll back).
  Future<void> savePinData(PinData data) async {
    await _storage.write(key: StorageKeys.pinData, value: data._encode());
  }

  Future<PinData?> getPinData() async {
    final raw = await _storage.read(key: StorageKeys.pinData);
    return raw == null ? null : PinData._tryDecode(raw);
  }

  Future<bool> hasPin() async {
    return await _storage.read(key: StorageKeys.pinData) != null;
  }

  Future<void> clearPin() async {
    await Future.wait([
      _delete(StorageKeys.pinData),
      _delete(StorageKeys.biometricEnabled),
    ]);
    await clearPinAttemptState();
  }

  Future<int> getPinAttemptCount() async {
    final value = await _storage.read(key: StorageKeys.pinAttemptCount);
    return int.tryParse(value ?? '') ?? 0;
  }

  Future<void> setPinAttemptCount(int count) async {
    await _storage.write(
      key: StorageKeys.pinAttemptCount,
      value: count.toString(),
    );
  }

  Future<DateTime?> getPinLockoutUntil() async {
    final value = await _storage.read(key: StorageKeys.pinLockoutUntil);
    if (value == null) return null;
    return DateTime.tryParse(value);
  }

  Future<void> setPinLockoutUntil(DateTime? until) async {
    if (until == null) {
      await _delete(StorageKeys.pinLockoutUntil);
    } else {
      await _storage.write(
        key: StorageKeys.pinLockoutUntil,
        value: until.toUtc().toIso8601String(),
      );
    }
  }

  Future<void> clearPinAttemptState() async {
    await Future.wait([
      _delete(StorageKeys.pinAttemptCount),
      _delete(StorageKeys.pinLockoutUntil),
    ]);
  }

  Future<void> setBiometricEnabled(bool enabled) async {
    await _storage.write(
      key: StorageKeys.biometricEnabled,
      value: enabled ? 'true' : 'false',
    );
  }

  Future<bool> getBiometricEnabled() async {
    final value = await _storage.read(key: StorageKeys.biometricEnabled);
    return value == 'true';
  }

  Future<void> clearAll() async {
    await _haltMigration();
    await _storage.deleteAll();
    await _storage.deleteAll(iOptions: _legacyIOptions);
  }
}
