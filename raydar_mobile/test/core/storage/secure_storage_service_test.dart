import 'package:flutter_secure_storage_platform_interface/flutter_secure_storage_platform_interface.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/storage/secure_storage_service.dart';
import 'package:raydar_mobile/core/storage/storage_keys.dart';

/// In-memory fake standing in for the native keychain, so the migration
/// logic (secure_storage_service.dart) can be exercised without a device.
class _FakeSecureStoragePlatform extends FlutterSecureStoragePlatform {
  final Map<String, String> store = {};
  int writeCalls = 0;

  @override
  Future<String?> read({
    required String key,
    required Map<String, String> options,
  }) async => store[key];

  @override
  Future<void> write({
    required String key,
    required String value,
    required Map<String, String> options,
  }) async {
    writeCalls++;
    store[key] = value;
  }

  @override
  Future<bool> containsKey({
    required String key,
    required Map<String, String> options,
  }) async => store.containsKey(key);

  @override
  Future<void> delete({
    required String key,
    required Map<String, String> options,
  }) async => store.remove(key);

  @override
  Future<Map<String, String>> readAll({
    required Map<String, String> options,
  }) async => Map.of(store);

  @override
  Future<void> deleteAll({required Map<String, String> options}) async =>
      store.clear();
}

void main() {
  late _FakeSecureStoragePlatform fake;

  setUp(() {
    fake = _FakeSecureStoragePlatform();
    FlutterSecureStoragePlatform.instance = fake;
  });

  test(
    'reading the access token migrates an existing item, keeping its value',
    () async {
      fake.store['access_token'] = 'pre-migration-token';
      final service = SecureStorageService();

      final token = await service.getAccessToken();

      expect(token, 'pre-migration-token');
      expect(fake.store['access_token'], 'pre-migration-token');
      expect(fake.writeCalls, 1); // re-written once, under the new options
    },
  );

  test('a signed-out install (no stored token) stays signed out', () async {
    final service = SecureStorageService();

    expect(await service.getAccessToken(), isNull);
    expect(await service.getRefreshToken(), isNull);
    expect(fake.writeCalls, 0); // nothing to migrate, no spurious writes
  });

  test(
    'logout after upgrade clears the PIN and cached user, not just tokens',
    () async {
      // Everything an upgraded install could still be holding under the old
      // keychain accessibility. Deletes carry the *current* accessibility, so
      // anything the migration skips would survive logout.
      for (final key in StorageKeys.all) {
        fake.store[key] = 'legacy-$key';
      }
      final service = SecureStorageService();

      await service.clearAll();

      expect(
        fake.writeCalls,
        StorageKeys.all.length,
      ); // every key migrated first
      expect(fake.store, isEmpty);
    },
  );

  test('migration runs once per process, not on every read', () async {
    fake.store['access_token'] = 'token';
    fake.store['refresh_token'] = 'refresh';
    final service = SecureStorageService();

    await service.getAccessToken();
    await service.getAccessToken();
    await service.getRefreshToken();

    expect(fake.writeCalls, 2); // one per key, migrated exactly once
  });
}
