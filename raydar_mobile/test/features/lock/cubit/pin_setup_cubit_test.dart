import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_state.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_setup_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_setup_state.dart';
import 'package:raydar_mobile/features/lock/services/biometric_service.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockLockRepository repository;
  late MockLockCubit lockCubit;

  setUp(() {
    repository = MockLockRepository();
    lockCubit = MockLockCubit();
    when(() => repository.setPin(any())).thenAnswer((_) async {});
    when(() => repository.setBiometricEnabled(any())).thenAnswer((_) async {});
    when(() => repository.rememberBiometricState()).thenAnswer((_) async {});
    when(
      () =>
          lockCubit.onPinSet(biometricEnabled: any(named: 'biometricEnabled')),
    ).thenReturn(null);
    // Default: device supports biometrics, so it's enabled on save by default.
    when(
      () => lockCubit.state,
    ).thenReturn(const LockState(biometric: BiometricKind.fingerprint));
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
        // Biometric is enabled by default when the device supports it.
        verify(() => repository.setBiometricEnabled(true)).called(1);
        verify(() => repository.rememberBiometricState()).called(1);
        verify(() => lockCubit.onPinSet(biometricEnabled: true)).called(1);
      },
    );

    blocTest<PinSetupCubit, PinSetupState>(
      'leaves biometric disabled when the device has no biometric hardware',
      build: () {
        when(() => lockCubit.state).thenReturn(const LockState());
        return buildCubit();
      },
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
        verify(() => repository.setBiometricEnabled(false)).called(1);
        verifyNever(() => repository.rememberBiometricState());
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
