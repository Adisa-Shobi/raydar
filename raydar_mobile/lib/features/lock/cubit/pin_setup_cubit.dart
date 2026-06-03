import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_entry.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_setup_state.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';

class PinSetupCubit extends Cubit<PinSetupState> {
  PinSetupCubit({
    required LockRepository repository,
    required LockCubit lockCubit,
    int pinLength = 6,
  }) : _repository = repository,
       _lockCubit = lockCubit,
       _pinLength = pinLength,
       super(const PinSetupState());

  final LockRepository _repository;
  final LockCubit _lockCubit;
  final int _pinLength;

  int get pinLength => _pinLength;

  void enterDigit(String digit) {
    if (_isInputBlocked()) return;
    final next = appendPinDigit(state.entry, digit, max: _pinLength);
    if (next == null) return;
    emit(state.copyWith(entry: next, clearError: true));
    if (next.length == _pinLength) _onComplete(next);
  }

  void deleteDigit() {
    if (_isInputBlocked()) return;
    final next = trimLastPinDigit(state.entry);
    if (next == null) return;
    emit(state.copyWith(entry: next, clearError: true));
  }

  bool _isInputBlocked() {
    return state.status == PinSetupStatus.saving ||
        state.status == PinSetupStatus.mismatch;
  }

  void backToCreate() {
    emit(
      state.copyWith(
        step: PinSetupStep.create,
        firstPin: '',
        entry: '',
        status: PinSetupStatus.idle,
        clearError: true,
      ),
    );
  }

  void resetAfterMismatch() {
    if (isClosed) return;
    if (state.status != PinSetupStatus.mismatch) return;
    emit(
      state.copyWith(
        entry: '',
        firstPin: '',
        step: PinSetupStep.create,
        status: PinSetupStatus.idle,
      ),
    );
  }

  Future<void> _onComplete(String pin) async {
    if (state.step == PinSetupStep.create) {
      emit(
        state.copyWith(
          step: PinSetupStep.confirm,
          firstPin: pin,
          entry: '',
          status: PinSetupStatus.idle,
        ),
      );
      return;
    }

    if (pin != state.firstPin) {
      emit(state.copyWith(status: PinSetupStatus.mismatch));
      return;
    }

    emit(state.copyWith(status: PinSetupStatus.saving));
    try {
      // Biometric unlock is on by default whenever the device supports it.
      final enableBiometric = _lockCubit.state.biometricAvailable;
      await _repository.setPin(pin);
      await _repository.setBiometricEnabled(enableBiometric);
      if (enableBiometric) {
        // Snapshot enrollment so a later biometric change invalidates the opt-in.
        await _repository.rememberBiometricState();
      }
      if (isClosed) return;
      _lockCubit.onPinSet(biometricEnabled: enableBiometric);
      emit(state.copyWith(status: PinSetupStatus.complete));
    } catch (err, stack) {
      AppLogger.error('PIN setup save failed', err, stack);
      if (isClosed) return;
      emit(
        state.copyWith(
          status: PinSetupStatus.error,
          errorMessage: 'Could not save PIN. Try again.',
        ),
      );
    }
  }
}
