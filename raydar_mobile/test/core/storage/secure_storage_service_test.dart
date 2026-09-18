import 'dart:async';

import 'package:flutter_secure_storage_platform_interface/flutter_secure_storage_platform_interface.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/storage/secure_storage_service.dart';
import 'package:raydar_mobile/core/storage/storage_keys.dart';

/// Stands in for the native keychain.
///
/// It cannot model kSecAttrAccessible: these tests run on the macOS host, so
/// FlutterSecureStorage._selectOptions picks mOptions and the iOptions the
/// service passes never arrive. The clear paths issue a second delete under the
/// old accessibility, so the counters below are what proves it is still there.
class _FakeSecureStoragePlatform extends FlutterSecureStoragePlatform {
  final Map<String, String> store = {};
  int writeCalls = 0;
  int deleteAllCalls = 0;
  final List<String> deletedKeys = [];

  /// Parks every read until completed, so a test can interleave a clear.
  Completer<void>? readGate;
  bool failNextWrite = false;

  @override
  Future<String?> read({
    required String key,
    required Map<String, String> options,
  }) async {
    // Captured first: the gate models the value having already come back from
    // the keychain, with the delete landing while the await is parked.
    final value = store[key];
    await readGate?.future;
    return value;
  }

  @override
  Future<void> write({
    required String key,
    required String value,
    required Map<String, String> options,
  }) async {
    if (failNextWrite) {
      failNextWrite = false;
      throw Exception('keychain unavailable');
    }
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
  }) async {
    deletedKeys.add(key);
    store.remove(key);
  }

  @override
  Future<Map<String, String>> readAll({
    required Map<String, String> options,
  }) async => Map.of(store);

  @override
  Future<void> deleteAll({required Map<String, String> options}) async {
    deleteAllCalls++;
    store.clear();
  }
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
      for (final key in StorageKeys.all) {
        fake.store[key] = 'legacy-$key';
      }
      final service = SecureStorageService();

      await service.clearAll();

      expect(fake.store, isEmpty);
    },
  );

  // The migration is best-effort, so logout must not depend on it having run:
  // an item it never rewrote is still at the old accessibility, where a single
  // deleteAll cannot see it.
  test('logout clears under the old accessibility as well', () async {
    final service = SecureStorageService();

    await service.clearAll();

    expect(fake.deleteAllCalls, 2);
  });

  // A failed pass arms the retry, so a later read can start a second pass that
  // is still in flight when logout lands. It read the token before the delete,
  // and writing it back would outlive the session.
  test(
    'a clear during a retried migration does not restore the token',
    () async {
      fake.store[StorageKeys.accessToken] = 'stale';
      final service = SecureStorageService();

      fake.failNextWrite = true;
      await service.getAccessToken();

      final gate = Completer<void>();
      fake.readGate = gate;
      final retried = service.getAccessToken();
      final logout = service.clearTokens();
      fake.readGate = null;
      gate.complete();
      await Future.wait([retried, logout]);

      expect(fake.store[StorageKeys.accessToken], isNull);
    },
  );

  test('clearTokens covers both accessibilities per token', () async {
    final service = SecureStorageService();

    await service.clearTokens();

    expect(
      fake.deletedKeys,
      containsAll([StorageKeys.accessToken, StorageKeys.refreshToken]),
    );
    expect(
      fake.deletedKeys.where((k) => k == StorageKeys.accessToken),
      hasLength(2),
    );
  });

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
