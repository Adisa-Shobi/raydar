import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_entry.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_unlock_state.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';

class PinUnlockCubit extends Cubit<PinUnlockState> {
  PinUnlockCubit({
    required LockRepository repository,
    required LockCubit lockCubit,
    int pinLength = 6,
  }) : _repository = repository,
       _lockCubit = lockCubit,
       _pinLength = pinLength,
       super(const PinUnlockState());

  final LockRepository _repository;
  final LockCubit _lockCubit;
  final int _pinLength;
  Timer? _lockoutTimer;
  bool _initialized = false;

  int get pinLength => _pinLength;

  /// Awaited by the screen before allowing input so an active lockout
  /// cannot be bypassed by typing during hydration.
  Future<void> init() async {
    if (_initialized) return;
    _initialized = true;
    try {
      final lockout = await _repository.getLockoutState();
      if (isClosed) return;
      if (lockout.isCurrentlyLocked) {
        emit(
          state.copyWith(
            status: PinUnlockStatus.lockedOut,
            attemptCount: lockout.attemptCount,
            lockoutUntil: lockout.lockoutUntil,
          ),
        );
        _startLockoutTimer();
      } else if (lockout.attemptCount > 0) {
        emit(state.copyWith(attemptCount: lockout.attemptCount));
      }
    } catch (err, stack) {
      AppLogger.warning('PinUnlockCubit init failed: $err\n$stack');
    }
  }

  void enterDigit(String digit) {
    if (_isInputBlocked()) return;
    final next = appendPinDigit(state.entry, digit, max: _pinLength);
    if (next == null) return;
    emit(state.copyWith(entry: next, status: PinUnlockStatus.idle));
    if (next.length == _pinLength) _verify(next);
  }

  void deleteDigit() {
    if (_isInputBlocked()) return;
    final next = trimLastPinDigit(state.entry);
    if (next == null) return;
    emit(state.copyWith(entry: next, status: PinUnlockStatus.idle));
  }

  bool _isInputBlocked() {
    return state.isBusy || state.status == PinUnlockStatus.error;
  }

  Future<void> tryBiometric({String reason = 'Sign in to Raydar'}) async {
    // Biometric bypasses PIN lockout; OS rate-limits separately.
    final wasLockedOut = state.status == PinUnlockStatus.lockedOut;
    if (state.isBusy && !wasLockedOut) return;
    // Don't pre-empt the 700ms error message with a biometric prompt.
    if (state.status == PinUnlockStatus.error) return;

    emit(state.copyWith(status: PinUnlockStatus.biometricScanning));
    final ok = await _repository.authenticateWithBiometric(reason: reason);
    if (!ok) {
      emit(
        state.copyWith(
          status: state.isLockedOut
              ? PinUnlockStatus.lockedOut
              : PinUnlockStatus.idle,
        ),
      );
      return;
    }
    await _onSuccess();
  }

  void reset() {
    if (state.status == PinUnlockStatus.success) return;
    if (state.status == PinUnlockStatus.lockedOut) return;
    emit(state.copyWith(entry: '', status: PinUnlockStatus.idle));
  }

  @override
  Future<void> close() {
    _lockoutTimer?.cancel();
    return super.close();
  }

  Future<void> _verify(String pin) async {
    emit(state.copyWith(status: PinUnlockStatus.verifying));
    try {
      final match = await _repository.verifyPin(pin);
      if (match) {
        await _onSuccess();
      } else {
        await _onFailure();
      }
    } catch (err, stack) {
      AppLogger.error('PIN verify failed', err, stack);
      // Count storage faults as failed attempts; otherwise lockout is skirtable.
      await _onFailure();
    }
  }

  Future<void> _onSuccess() async {
    try {
      await _repository.clearLockoutState();
    } catch (err, stack) {
      AppLogger.warning('clearLockoutState failed: $err\n$stack');
    }
    _lockoutTimer?.cancel();
    _lockCubit.markUnlocked();
    emit(
      state.copyWith(
        status: PinUnlockStatus.success,
        attemptCount: 0,
        lockoutUntil: null,
      ),
    );
  }

  Future<void> _onFailure() async {
    try {
      final next = await _repository.recordFailedAttempt();
      if (isClosed) return;
      if (next.isCurrentlyLocked) {
        emit(
          state.copyWith(
            entry: '',
            status: PinUnlockStatus.lockedOut,
            attemptCount: next.attemptCount,
            lockoutUntil: next.lockoutUntil,
          ),
        );
        _startLockoutTimer();
      } else {
        emit(
          state.copyWith(
            status: PinUnlockStatus.error,
            attemptCount: next.attemptCount,
          ),
        );
      }
    } catch (err, stack) {
      AppLogger.warning('recordFailedAttempt failed: $err\n$stack');
      emit(state.copyWith(status: PinUnlockStatus.error));
    }
  }

  void _startLockoutTimer() {
    _lockoutTimer?.cancel();
    final remaining = state.remainingLockout;
    if (remaining == Duration.zero) return;
    _lockoutTimer = Timer(remaining + const Duration(milliseconds: 50), () {
      if (isClosed) return;
      if (state.isLockedOut) {
        // Race: another failure extended the lockout while waiting.
        _startLockoutTimer();
        return;
      }
      emit(
        state.copyWith(
          entry: '',
          status: PinUnlockStatus.idle,
          lockoutUntil: null,
        ),
      );
    });
  }
}
