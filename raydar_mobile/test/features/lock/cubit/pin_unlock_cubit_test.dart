import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_unlock_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_unlock_state.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockLockRepository repository;
  late MockLockCubit lockCubit;

  setUp(() {
    repository = MockLockRepository();
    lockCubit = MockLockCubit();
    when(() => lockCubit.markUnlocked()).thenReturn(null);
    when(
      () => repository.getLockoutState(),
    ).thenAnswer((_) async => const LockoutState());
    when(() => repository.clearLockoutState()).thenAnswer((_) async {});
  });

  PinUnlockCubit buildCubit() =>
      PinUnlockCubit(repository: repository, lockCubit: lockCubit);

  group('PinUnlockCubit', () {
    blocTest<PinUnlockCubit, PinUnlockState>(
      'correct PIN emits success and marks unlocked',
      setUp: () {
        when(
          () => repository.verifyPin('142536'),
        ).thenAnswer((_) async => true);
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        for (final d in '142536'.split('')) {
          cubit.enterDigit(d);
        }
      },
      wait: const Duration(milliseconds: 10),
      verify: (cubit) {
        expect(cubit.state.status, PinUnlockStatus.success);
        verify(() => lockCubit.markUnlocked()).called(1);
        verify(() => repository.clearLockoutState()).called(1);
      },
    );

    blocTest<PinUnlockCubit, PinUnlockState>(
      'incorrect PIN below threshold emits error',
      setUp: () {
        when(() => repository.verifyPin(any())).thenAnswer((_) async => false);
        when(
          () => repository.recordFailedAttempt(),
        ).thenAnswer((_) async => const LockoutState(attemptCount: 1));
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        for (final d in '999999'.split('')) {
          cubit.enterDigit(d);
        }
      },
      wait: const Duration(milliseconds: 10),
      verify: (cubit) {
        expect(cubit.state.status, PinUnlockStatus.error);
        expect(cubit.state.attemptCount, 1);
        verifyNever(() => lockCubit.markUnlocked());
        verify(() => repository.recordFailedAttempt()).called(1);
      },
    );

    blocTest<PinUnlockCubit, PinUnlockState>(
      'verifyPin throwing still records the attempt',
      setUp: () {
        when(() => repository.verifyPin(any())).thenThrow(Exception('storage'));
        when(
          () => repository.recordFailedAttempt(),
        ).thenAnswer((_) async => const LockoutState(attemptCount: 1));
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        for (final d in '999999'.split('')) {
          cubit.enterDigit(d);
        }
      },
      wait: const Duration(milliseconds: 10),
      verify: (_) {
        verify(() => repository.recordFailedAttempt()).called(1);
      },
    );

    blocTest<PinUnlockCubit, PinUnlockState>(
      'incorrect PIN at threshold triggers lockedOut',
      setUp: () {
        when(() => repository.verifyPin(any())).thenAnswer((_) async => false);
        when(() => repository.recordFailedAttempt()).thenAnswer(
          (_) async => LockoutState(
            attemptCount: 5,
            lockoutUntil: DateTime.now().toUtc().add(
              const Duration(seconds: 30),
            ),
          ),
        );
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        for (final d in '999999'.split('')) {
          cubit.enterDigit(d);
        }
      },
      wait: const Duration(milliseconds: 10),
      verify: (cubit) {
        expect(cubit.state.status, PinUnlockStatus.lockedOut);
        expect(cubit.state.attemptCount, 5);
        expect(cubit.state.isLockedOut, isTrue);
        expect(cubit.state.entry, '');
      },
    );

    blocTest<PinUnlockCubit, PinUnlockState>(
      'enterDigit is ignored while locked out',
      setUp: () {
        when(() => repository.getLockoutState()).thenAnswer(
          (_) async => LockoutState(
            attemptCount: 5,
            lockoutUntil: DateTime.now().toUtc().add(
              const Duration(minutes: 30),
            ),
          ),
        );
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        for (final d in '12345'.split('')) {
          cubit.enterDigit(d);
        }
      },
      verify: (cubit) {
        expect(cubit.state.status, PinUnlockStatus.lockedOut);
        expect(cubit.state.entry, '');
      },
    );

    blocTest<PinUnlockCubit, PinUnlockState>(
      'enterDigit is ignored during error state',
      setUp: () {
        when(() => repository.verifyPin(any())).thenAnswer((_) async => false);
        when(
          () => repository.recordFailedAttempt(),
        ).thenAnswer((_) async => const LockoutState(attemptCount: 1));
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        for (final d in '999999'.split('')) {
          cubit.enterDigit(d);
        }
        // Now in error state. Further digits must not append.
        cubit.enterDigit('1');
      },
      wait: const Duration(milliseconds: 10),
      verify: (cubit) {
        expect(cubit.state.status, PinUnlockStatus.error);
        expect(cubit.state.entry, '999999');
      },
    );

    blocTest<PinUnlockCubit, PinUnlockState>(
      'reset clears entry while in error',
      build: buildCubit,
      seed: () =>
          const PinUnlockState(entry: '99', status: PinUnlockStatus.error),
      act: (cubit) => cubit.reset(),
      expect: () => [
        isA<PinUnlockState>()
            .having((s) => s.entry, 'entry', '')
            .having((s) => s.status, 'status', PinUnlockStatus.idle),
      ],
    );

    blocTest<PinUnlockCubit, PinUnlockState>(
      'reset is a no-op while locked out',
      build: buildCubit,
      seed: () => PinUnlockState(
        status: PinUnlockStatus.lockedOut,
        attemptCount: 5,
        lockoutUntil: DateTime.now().toUtc().add(const Duration(minutes: 5)),
      ),
      act: (cubit) => cubit.reset(),
      expect: () => [],
    );

    blocTest<PinUnlockCubit, PinUnlockState>(
      'tryBiometric success clears lockout state and unlocks',
      setUp: () {
        when(
          () => repository.authenticateWithBiometric(
            reason: any(named: 'reason'),
          ),
        ).thenAnswer((_) async => true);
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        await cubit.tryBiometric();
      },
      verify: (cubit) {
        expect(cubit.state.status, PinUnlockStatus.success);
        verify(() => lockCubit.markUnlocked()).called(1);
        verify(() => repository.clearLockoutState()).called(1);
      },
    );

    blocTest<PinUnlockCubit, PinUnlockState>(
      'tryBiometric failure returns to idle',
      setUp: () {
        when(
          () => repository.authenticateWithBiometric(
            reason: any(named: 'reason'),
          ),
        ).thenAnswer((_) async => false);
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        await cubit.tryBiometric();
      },
      verify: (cubit) {
        expect(cubit.state.status, PinUnlockStatus.idle);
        verifyNever(() => lockCubit.markUnlocked());
      },
    );

    blocTest<PinUnlockCubit, PinUnlockState>(
      'tryBiometric is ignored during error state',
      setUp: () {
        when(
          () => repository.authenticateWithBiometric(
            reason: any(named: 'reason'),
          ),
        ).thenAnswer((_) async => true);
      },
      build: buildCubit,
      seed: () => const PinUnlockState(
        entry: '999999',
        status: PinUnlockStatus.error,
        attemptCount: 1,
      ),
      act: (cubit) => cubit.tryBiometric(),
      expect: () => [],
      verify: (_) {
        verifyNever(
          () => repository.authenticateWithBiometric(
            reason: any(named: 'reason'),
          ),
        );
      },
    );

    blocTest<PinUnlockCubit, PinUnlockState>(
      'tryBiometric is ignored while locked out',
      setUp: () {
        when(() => repository.getLockoutState()).thenAnswer(
          (_) async => LockoutState(
            attemptCount: 5,
            lockoutUntil: DateTime.now().toUtc().add(
              const Duration(minutes: 30),
            ),
          ),
        );
        when(
          () => repository.authenticateWithBiometric(
            reason: any(named: 'reason'),
          ),
        ).thenAnswer((_) async => true);
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        await cubit.tryBiometric();
      },
      verify: (cubit) {
        expect(cubit.state.status, PinUnlockStatus.lockedOut);
        verifyNever(() => lockCubit.markUnlocked());
        verifyNever(
          () => repository.authenticateWithBiometric(
            reason: any(named: 'reason'),
          ),
        );
      },
    );
  });
}
