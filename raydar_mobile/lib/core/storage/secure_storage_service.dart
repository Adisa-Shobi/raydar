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

  Future<void> clearAll() => _storage.deleteAll();
}
