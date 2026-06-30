import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_unlock_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_unlock_state.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockLockRepository repository;

  setUp(() {
    repository = MockLockRepository();
    when(
      () => repository.getLockoutState(),
    ).thenAnswer((_) async => const LockoutState());
    when(() => repository.clearLockoutState()).thenAnswer((_) async {});
  });

  PinUnlockCubit buildCubit() => PinUnlockCubit(repository: repository);

  group('PinUnlockCubit', () {
    blocTest<PinUnlockCubit, PinUnlockState>(
      'correct PIN emits success',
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
        verifyNever(
          () => repository.authenticateWithBiometric(
            reason: any(named: 'reason'),
          ),
        );
      },
    );

    // Real-time (not fakeAsync): LockoutHandler's auto-clear timer derives its
    // delay from defaultNow() → DateTime.now(), which fakeAsync can't control.
    // The 250ms wait covers the ~130ms timer (80ms window + 50ms margin).
    test('lockout auto-clears to idle once the window elapses', () async {
      final until = DateTime.now().toUtc().add(
        const Duration(milliseconds: 80),
      );
      when(() => repository.getLockoutState()).thenAnswer(
        (_) async => LockoutState(attemptCount: 5, lockoutUntil: until),
      );

      final cubit = buildCubit();
      await cubit.init();
      expect(cubit.state.status, PinUnlockStatus.lockedOut);

      await Future<void>.delayed(const Duration(milliseconds: 250));
      expect(cubit.state.status, PinUnlockStatus.idle);
      expect(cubit.state.lockoutUntil, isNull);

      await cubit.close();
    });
  });
}
