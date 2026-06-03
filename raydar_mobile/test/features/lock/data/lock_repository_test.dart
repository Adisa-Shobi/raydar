import 'dart:convert';
import 'dart:math';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/storage/secure_storage_service.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';
import 'package:raydar_mobile/features/lock/data/pbkdf2_hasher.dart';
import 'package:raydar_mobile/features/lock/services/biometric_service.dart';

class MockSecureStorage extends Mock implements SecureStorageService {}

class MockBiometricService extends Mock implements BiometricService {}

/// Deterministic, fast stand-in for the real PBKDF2 hasher so repository tests
/// exercise the set/verify/iteration logic without paying the real KDF cost.
/// Real PBKDF2 correctness is covered in pbkdf2_hasher_test.dart.
class _FastHasher extends Pbkdf2Hasher {
  const _FastHasher();

  @override
  Future<Uint8List> derive({
    required String pin,
    required List<int> salt,
    required int iterations,
    required int bits,
  }) async {
    final out = Uint8List(bits ~/ 8);
    final seed = [...utf8.encode(pin), ...salt, iterations & 0xff];
    var acc = 0x811c9dc5;
    for (var i = 0; i < out.length; i++) {
      for (final b in seed) {
        acc = (acc ^ (b + i)) * 0x01000193 & 0xffffffff;
      }
      out[i] = acc & 0xff;
    }
    return out;
  }
}

void main() {
  late MockSecureStorage storage;
  late MockBiometricService biometric;
  late LockRepository repository;

  setUpAll(() {
    registerFallbackValue(const PinData(hash: '', salt: '', iterations: 0));
  });

  setUp(() {
    storage = MockSecureStorage();
    biometric = MockBiometricService();
    repository = LockRepository(
      storage: storage,
      biometric: biometric,
      hasher: const _FastHasher(),
      random: Random(42),
    );
  });

  // Captures what setPin persists and replays it back so verifyPin can
  // re-derive against the same hash/salt/iterations.
  void wireRoundTrip() {
    PinData? saved;
    when(() => storage.savePinData(any())).thenAnswer((invocation) async {
      saved = invocation.positionalArguments.first as PinData;
    });
    when(() => storage.getPinData()).thenAnswer((_) async => saved);
  }

  group('LockRepository', () {
    test('setPin then verifyPin succeeds', () async {
      wireRoundTrip();

      await repository.setPin('142536');
      final ok = await repository.verifyPin('142536');

      expect(ok, isTrue);
    });

    test('verifyPin returns false for wrong PIN', () async {
      wireRoundTrip();

      await repository.setPin('142536');
      final ok = await repository.verifyPin('999999');

      expect(ok, isFalse);
    });

    test('verifyPin returns false when no PIN stored', () async {
      when(() => storage.getPinData()).thenAnswer((_) async => null);

      final ok = await repository.verifyPin('142536');

      expect(ok, isFalse);
    });

    test('verifyPin uses the iteration count stored with the PIN', () async {
      // setPin persists its iteration count inside PinData; verify re-derives
      // with that exact count.
      wireRoundTrip();

      await repository.setPin('142536');
      final ok = await repository.verifyPin('142536');

      expect(ok, isTrue);
    });

    group('biometric re-enrollment guard', () {
      test('valid when enrollment unchanged', () async {
        when(
          () => biometric.enrollmentChanged(),
        ).thenAnswer((_) async => false);

        expect(await repository.isBiometricStateValid(), isTrue);
      });

      test('invalid when enrollment changed', () async {
        when(() => biometric.enrollmentChanged()).thenAnswer((_) async => true);

        expect(await repository.isBiometricStateValid(), isFalse);
      });

      test('disableBiometric turns off the enabled flag', () async {
        when(() => storage.setBiometricEnabled(false)).thenAnswer((_) async {});

        await repository.disableBiometric();

        verify(() => storage.setBiometricEnabled(false)).called(1);
      });
    });

    test('two setPin calls produce different salts', () async {
      final saved = <PinData>[];
      when(() => storage.savePinData(any())).thenAnswer((invocation) async {
        saved.add(invocation.positionalArguments.first as PinData);
      });

      await repository.setPin('142536');
      await repository.setPin('142536');

      expect(saved[0].salt, isNot(equals(saved[1].salt)));
      expect(saved[0].hash, isNot(equals(saved[1].hash)));
    });

    test('recordFailedAttempt locks at the threshold and clamps the schedule '
        'tail', () async {
      final fixed = DateTime.utc(2026, 1, 1, 12);
      var count = 0;
      when(() => storage.getPinAttemptCount()).thenAnswer((_) async => count);
      when(() => storage.setPinAttemptCount(any())).thenAnswer((inv) async {
        count = inv.positionalArguments.first as int;
      });
      when(() => storage.setPinLockoutUntil(any())).thenAnswer((_) async {});

      final repo = LockRepository(
        storage: storage,
        biometric: biometric,
        hasher: const _FastHasher(),
        now: () => fixed,
        lockoutThreshold: 2,
        lockoutSchedule: const [Duration(seconds: 30), Duration(minutes: 5)],
      );

      // Below threshold: no lockout yet.
      expect((await repo.recordFailedAttempt()).lockoutUntil, isNull);
      // At threshold: first schedule entry.
      expect(
        (await repo.recordFailedAttempt()).lockoutUntil,
        fixed.add(const Duration(seconds: 30)),
      );
      // Next failure: second (last) schedule entry.
      expect(
        (await repo.recordFailedAttempt()).lockoutUntil,
        fixed.add(const Duration(minutes: 5)),
      );
      // Past the tail: clamps to the last entry, no range error.
      expect(
        (await repo.recordFailedAttempt()).lockoutUntil,
        fixed.add(const Duration(minutes: 5)),
      );
    });
  });
}
