import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_setup_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_setup_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockLockRepository repository;
  late MockLockCubit lockCubit;

  setUp(() {
    repository = MockLockRepository();
    lockCubit = MockLockCubit();
    when(() => repository.setPin(any())).thenAnswer((_) async {});
    when(() => repository.setBiometricEnabled(any())).thenAnswer((_) async {});
    when(
      () =>
          lockCubit.onPinSet(biometricEnabled: any(named: 'biometricEnabled')),
    ).thenReturn(null);
  });

  PinSetupCubit buildCubit() =>
      PinSetupCubit(repository: repository, lockCubit: lockCubit);

  group('PinSetupCubit', () {
    blocTest<PinSetupCubit, PinSetupState>(
      'transitions to confirm step after entering 6 digits',
      build: buildCubit,
      act: (cubit) {
        for (final d in '142536'.split('')) {
          cubit.enterDigit(d);
        }
      },
      verify: (cubit) {
        expect(cubit.state.step, PinSetupStep.confirm);
        expect(cubit.state.firstPin, '142536');
        expect(cubit.state.entry, '');
      },
    );

    blocTest<PinSetupCubit, PinSetupState>(
      'mismatch on confirm emits mismatch status',
      build: buildCubit,
      act: (cubit) async {
        for (final d in '142536'.split('')) {
          cubit.enterDigit(d);
        }
        for (final d in '999999'.split('')) {
          cubit.enterDigit(d);
        }
      },
      verify: (cubit) {
        expect(cubit.state.status, PinSetupStatus.mismatch);
      },
    );

    blocTest<PinSetupCubit, PinSetupState>(
      'matching confirm saves pin and emits complete',
      build: buildCubit,
      act: (cubit) async {
        for (final d in '142536'.split('')) {
          cubit.enterDigit(d);
        }
        for (final d in '142536'.split('')) {
          cubit.enterDigit(d);
        }
      },
      wait: const Duration(milliseconds: 100),
      verify: (cubit) {
        expect(cubit.state.status, PinSetupStatus.complete);
        verify(() => repository.setPin('142536')).called(1);
        verify(() => lockCubit.onPinSet(biometricEnabled: false)).called(1);
      },
    );

    blocTest<PinSetupCubit, PinSetupState>(
      'resetAfterMismatch returns to create step',
      build: buildCubit,
      seed: () => const PinSetupState(
        step: PinSetupStep.confirm,
        firstPin: '142536',
        entry: '999999',
        status: PinSetupStatus.mismatch,
      ),
      act: (cubit) => cubit.resetAfterMismatch(),
      verify: (cubit) {
        expect(cubit.state.step, PinSetupStep.create);
        expect(cubit.state.entry, '');
        expect(cubit.state.firstPin, '');
        expect(cubit.state.status, PinSetupStatus.idle);
      },
    );

    blocTest<PinSetupCubit, PinSetupState>(
      'deleteDigit removes the last entered digit',
      build: buildCubit,
      act: (cubit) {
        cubit.enterDigit('1');
        cubit.enterDigit('2');
        cubit.deleteDigit();
      },
      verify: (cubit) {
        expect(cubit.state.entry, '1');
      },
    );
  });
}
