import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/features/lock/cubit/change_pin_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/change_pin_state.dart';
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

  ChangePinCubit buildCubit() => ChangePinCubit(repository: repository);

  void enter(ChangePinCubit cubit, String pin) {
    for (final d in pin.split('')) {
      cubit.enterDigit(d);
    }
  }

  group('ChangePinCubit', () {
    blocTest<ChangePinCubit, ChangePinState>(
      'correct current PIN advances to create step',
      setUp: () {
        when(
          () => repository.verifyPin('111111'),
        ).thenAnswer((_) async => true);
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        enter(cubit, '111111');
      },
      wait: const Duration(milliseconds: 10),
      verify: (cubit) {
        expect(cubit.state.step, ChangePinStep.create);
        expect(cubit.state.entry, '');
        verify(() => repository.clearLockoutState()).called(1);
      },
    );

    blocTest<ChangePinCubit, ChangePinState>(
      'wrong current PIN records failure and shows error',
      setUp: () {
        when(() => repository.verifyPin(any())).thenAnswer((_) async => false);
        when(
          () => repository.recordFailedAttempt(),
        ).thenAnswer((_) async => const LockoutState(attemptCount: 1));
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        enter(cubit, '000000');
      },
      wait: const Duration(milliseconds: 10),
      verify: (cubit) {
        expect(cubit.state.status, ChangePinStatus.wrongCurrent);
        expect(cubit.state.step, ChangePinStep.verifyCurrent);
        verify(() => repository.recordFailedAttempt()).called(1);
      },
    );

    blocTest<ChangePinCubit, ChangePinState>(
      'matching new PIN saves and completes',
      setUp: () {
        when(
          () => repository.verifyPin('111111'),
        ).thenAnswer((_) async => true);
        when(() => repository.setPin('222222')).thenAnswer((_) async {});
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        enter(cubit, '111111'); // verify current (async)
        await Future<void>.delayed(const Duration(milliseconds: 5));
        enter(cubit, '222222'); // create new
        enter(cubit, '222222'); // confirm new (async save)
      },
      wait: const Duration(milliseconds: 20),
      verify: (cubit) {
        expect(cubit.state.status, ChangePinStatus.complete);
        verify(() => repository.setPin('222222')).called(1);
      },
    );

    blocTest<ChangePinCubit, ChangePinState>(
      'mismatched confirmation does not save',
      setUp: () {
        when(
          () => repository.verifyPin('111111'),
        ).thenAnswer((_) async => true);
      },
      build: buildCubit,
      act: (cubit) async {
        await cubit.init();
        enter(cubit, '111111'); // verify current (async)
        await Future<void>.delayed(const Duration(milliseconds: 5));
        enter(cubit, '222222'); // create new
        enter(cubit, '333333'); // confirm (mismatch)
      },
      wait: const Duration(milliseconds: 20),
      verify: (cubit) {
        expect(cubit.state.status, ChangePinStatus.mismatch);
        verifyNever(() => repository.setPin(any()));
      },
    );
  });
}
