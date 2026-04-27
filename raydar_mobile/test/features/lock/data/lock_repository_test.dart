import 'dart:math';

import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/storage/secure_storage_service.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';
import 'package:raydar_mobile/features/lock/services/biometric_service.dart';

class MockSecureStorage extends Mock implements SecureStorageService {}

class MockBiometricService extends Mock implements BiometricService {}

void main() {
  late MockSecureStorage storage;
  late MockBiometricService biometric;
  late LockRepository repository;

  setUp(() {
    storage = MockSecureStorage();
    biometric = MockBiometricService();
    repository = LockRepository(
      storage: storage,
      biometric: biometric,
      random: Random(42),
    );
  });

  group('LockRepository', () {
    test('setPin then verifyPin succeeds', () async {
      String? savedHash;
      String? savedSalt;
      when(
        () => storage.savePinHash(
          hash: any(named: 'hash'),
          salt: any(named: 'salt'),
        ),
      ).thenAnswer((invocation) async {
        savedHash = invocation.namedArguments[#hash] as String;
        savedSalt = invocation.namedArguments[#salt] as String;
      });
      when(() => storage.getPinHash()).thenAnswer((_) async => savedHash);
      when(() => storage.getPinSalt()).thenAnswer((_) async => savedSalt);

      await repository.setPin('142536');
      final ok = await repository.verifyPin('142536');

      expect(ok, isTrue);
    });

    test('verifyPin returns false for wrong PIN', () async {
      String? savedHash;
      String? savedSalt;
      when(
        () => storage.savePinHash(
          hash: any(named: 'hash'),
          salt: any(named: 'salt'),
        ),
      ).thenAnswer((invocation) async {
        savedHash = invocation.namedArguments[#hash] as String;
        savedSalt = invocation.namedArguments[#salt] as String;
      });
      when(() => storage.getPinHash()).thenAnswer((_) async => savedHash);
      when(() => storage.getPinSalt()).thenAnswer((_) async => savedSalt);

      await repository.setPin('142536');
      final ok = await repository.verifyPin('999999');

      expect(ok, isFalse);
    });

    test('verifyPin returns false when no PIN stored', () async {
      when(() => storage.getPinHash()).thenAnswer((_) async => null);
      when(() => storage.getPinSalt()).thenAnswer((_) async => null);

      final ok = await repository.verifyPin('142536');

      expect(ok, isFalse);
    });

    test('two setPin calls produce different salts', () async {
      final hashes = <String>[];
      final salts = <String>[];
      when(
        () => storage.savePinHash(
          hash: any(named: 'hash'),
          salt: any(named: 'salt'),
        ),
      ).thenAnswer((invocation) async {
        hashes.add(invocation.namedArguments[#hash] as String);
        salts.add(invocation.namedArguments[#salt] as String);
      });

      await repository.setPin('142536');
      await repository.setPin('142536');

      expect(salts[0], isNot(equals(salts[1])));
      expect(hashes[0], isNot(equals(hashes[1])));
    });
  });
}
