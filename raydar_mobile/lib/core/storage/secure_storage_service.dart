import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import 'storage_keys.dart';

class SecureStorageService {
  SecureStorageService()
    : _storage = const FlutterSecureStorage(
        aOptions: AndroidOptions(encryptedSharedPreferences: true),
      );

  final FlutterSecureStorage _storage;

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

  Future<String?> getAccessToken() =>
      _storage.read(key: StorageKeys.accessToken);

  Future<String?> getRefreshToken() =>
      _storage.read(key: StorageKeys.refreshToken);

  Future<void> clearTokens() async {
    await Future.wait([
      _storage.delete(key: StorageKeys.accessToken),
      _storage.delete(key: StorageKeys.refreshToken),
    ]);
  }

  // ── User info ──

  Future<void> saveUserInfo({
    required String userId,
    required String email,
    required String provider,
    required bool emailVerified,
    required bool onboardingComplete,
    required String notificationTopic,
  }) async {
    await Future.wait([
      _storage.write(key: StorageKeys.userId, value: userId),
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
        key: StorageKeys.notificationTopic,
        value: notificationTopic,
      ),
    ]);
  }

  Future<String?> getUserId() => _storage.read(key: StorageKeys.userId);

  Future<String?> getUserEmail() => _storage.read(key: StorageKeys.userEmail);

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

  Future<void> savePinHash({required String hash, required String salt}) async {
    // Sequential + rollback: partial save (hash without salt) breaks verifyPin.
    await _storage.write(key: StorageKeys.pinHash, value: hash);
    try {
      await _storage.write(key: StorageKeys.pinSalt, value: salt);
    } catch (_) {
      await _storage.delete(key: StorageKeys.pinHash);
      rethrow;
    }
  }

  Future<String?> getPinHash() => _storage.read(key: StorageKeys.pinHash);

  Future<String?> getPinSalt() => _storage.read(key: StorageKeys.pinSalt);

  Future<bool> hasPin() async {
    final hash = await getPinHash();
    final salt = await getPinSalt();
    return hash != null && salt != null;
  }

  Future<void> clearPin() async {
    await Future.wait([
      _storage.delete(key: StorageKeys.pinHash),
      _storage.delete(key: StorageKeys.pinSalt),
      _storage.delete(key: StorageKeys.biometricEnabled),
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
      await _storage.delete(key: StorageKeys.pinLockoutUntil);
    } else {
      await _storage.write(
        key: StorageKeys.pinLockoutUntil,
        value: until.toUtc().toIso8601String(),
      );
    }
  }

  Future<void> clearPinAttemptState() async {
    await Future.wait([
      _storage.delete(key: StorageKeys.pinAttemptCount),
      _storage.delete(key: StorageKeys.pinLockoutUntil),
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

  Future<void> clearAll() => _storage.deleteAll();
}
