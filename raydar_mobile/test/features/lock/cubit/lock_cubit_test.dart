import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_state.dart';
import 'package:raydar_mobile/features/lock/services/biometric_service.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockLockRepository repository;
  late MockBiometricService biometric;

  setUp(() {
    repository = MockLockRepository();
    biometric = MockBiometricService();
  });

  LockCubit buildCubit() =>
      LockCubit(repository: repository, biometric: biometric);

  group('LockCubit', () {
    test('initial state is empty and not ready', () {
      final cubit = buildCubit();
      expect(cubit.state.isReady, isFalse);
      expect(cubit.state.hasPin, isFalse);
      expect(cubit.state.isUnlocked, isFalse);
      expect(cubit.state.biometric, BiometricKind.none);
      expect(cubit.state.biometricEnabled, isFalse);
    });

    blocTest<LockCubit, LockState>(
      'load() reads hasPin + biometric availability and marks ready',
      setUp: () {
        when(() => repository.hasPin()).thenAnswer((_) async => true);
        when(
          () => repository.getBiometricEnabled(),
        ).thenAnswer((_) async => true);
        when(() => biometric.canCheck()).thenAnswer((_) async => true);
        when(
          () => biometric.primaryKind(),
        ).thenAnswer((_) async => BiometricKind.faceId);
      },
      build: buildCubit,
      act: (cubit) => cubit.load(),
      expect: () => [
        isA<LockState>()
            .having((s) => s.isReady, 'isReady', true)
            .having((s) => s.hasPin, 'hasPin', true)
            .having((s) => s.biometric, 'biometric', BiometricKind.faceId)
            .having((s) => s.biometricEnabled, 'biometricEnabled', true),
      ],
    );

    blocTest<LockCubit, LockState>(
      'load() failure marks ready with safe defaults',
      setUp: () {
        when(() => repository.hasPin()).thenThrow(Exception('storage hung'));
      },
      build: buildCubit,
      act: (cubit) => cubit.load(),
      expect: () => [
        isA<LockState>()
            .having((s) => s.isReady, 'isReady', true)
            .having((s) => s.hasPin, 'hasPin', false)
            .having((s) => s.biometric, 'biometric', BiometricKind.none),
      ],
    );

    blocTest<LockCubit, LockState>(
      'load() with no biometric returns BiometricKind.none and marks ready',
      setUp: () {
        when(() => repository.hasPin()).thenAnswer((_) async => false);
        when(
          () => repository.getBiometricEnabled(),
        ).thenAnswer((_) async => false);
        when(() => biometric.canCheck()).thenAnswer((_) async => false);
      },
      build: buildCubit,
      act: (cubit) => cubit.load(),
      expect: () => [
        isA<LockState>()
            .having((s) => s.isReady, 'isReady', true)
            .having((s) => s.hasPin, 'hasPin', false)
            .having((s) => s.biometric, 'biometric', BiometricKind.none),
      ],
    );

    blocTest<LockCubit, LockState>(
      'markUnlocked sets isUnlocked',
      build: buildCubit,
      act: (cubit) => cubit.markUnlocked(),
      expect: () => [
        isA<LockState>().having((s) => s.isUnlocked, 'isUnlocked', true),
      ],
    );

    blocTest<LockCubit, LockState>(
      'onPinSet sets hasPin and isUnlocked',
      build: buildCubit,
      act: (cubit) => cubit.onPinSet(biometricEnabled: true),
      expect: () => [
        isA<LockState>()
            .having((s) => s.hasPin, 'hasPin', true)
            .having((s) => s.isUnlocked, 'isUnlocked', true)
            .having((s) => s.biometricEnabled, 'biometricEnabled', true),
      ],
    );

    blocTest<LockCubit, LockState>(
      'onPinCleared resets PIN flags',
      build: buildCubit,
      seed: () => const LockState(
        hasPin: true,
        isUnlocked: true,
        biometricEnabled: true,
      ),
      act: (cubit) => cubit.onPinCleared(),
      expect: () => [
        isA<LockState>()
            .having((s) => s.hasPin, 'hasPin', false)
            .having((s) => s.isUnlocked, 'isUnlocked', false)
            .having((s) => s.biometricEnabled, 'biometricEnabled', false),
      ],
    );
  });
}
