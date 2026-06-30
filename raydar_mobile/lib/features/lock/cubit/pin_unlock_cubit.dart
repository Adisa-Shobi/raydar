import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/lock/cubit/lockout_handler.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_entry.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_unlock_state.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';
import 'package:raydar_mobile/features/lock/lock_constants.dart';

class PinUnlockCubit extends Cubit<PinUnlockState>
    with LockoutHandler<PinUnlockState> {
  PinUnlockCubit({
    required LockRepository repository,
    int pinLength = LockConstants.pinLength,
  }) : _repository = repository,
       _pinLength = pinLength,
       super(const PinUnlockState());

  final LockRepository _repository;
  final int _pinLength;
  bool _initialized = false;

  int get pinLength => _pinLength;

  @override
  LockRepository get lockRepository => _repository;
  @override
  DateTime? get lockoutUntil => state.lockoutUntil;
  @override
  bool get isLockedOut => state.isLockedOut;

  /// Awaited by the screen before allowing input so an active lockout
  /// cannot be bypassed by typing during hydration.
  Future<void> init() async {
    if (_initialized) return;
    _initialized = true;
    await hydrateLockout();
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
    if (state.isBusy) return;
    if (state.status == PinUnlockStatus.error) return;
    emit(state.copyWith(status: PinUnlockStatus.biometricScanning));
    final ok = await _repository.authenticateWithBiometric(reason: reason);
    if (isClosed) return;
    if (!ok) {
      emit(state.copyWith(status: PinUnlockStatus.idle));
      return;
    }
    await _onSuccess();
  }

  void reset() {
    if (isClosed) return;
    if (state.status == PinUnlockStatus.success) return;
    if (state.status == PinUnlockStatus.lockedOut) return;
    emit(state.copyWith(entry: '', status: PinUnlockStatus.idle));
  }

  @override
  Future<void> close() {
    cancelLockoutTimer();
    return super.close();
  }

  Future<void> _verify(String pin) async {
    emit(state.copyWith(status: PinUnlockStatus.verifying));
    try {
      final match = await _repository.verifyPin(pin);
      if (match) {
        await _onSuccess();
      } else {
        await recordFailure();
      }
    } catch (err, stack) {
      AppLogger.error('PIN verify failed', err, stack);
      // Count storage faults as failed attempts; otherwise lockout is skirtable.
      await recordFailure();
    }
  }

  Future<void> _onSuccess() async {
    try {
      await _repository.clearLockoutState();
    } catch (err, stack) {
      AppLogger.warning('clearLockoutState failed: $err\n$stack');
    }
    if (isClosed) return;
    cancelLockoutTimer();
    emit(
      state.copyWith(
        status: PinUnlockStatus.success,
        attemptCount: 0,
        lockoutUntil: null,
      ),
    );
  }

  // ── LockoutHandler hooks ──

  @override
  void onLockoutHydrated(LockoutState lockout) {
    if (lockout.isCurrentlyLocked) {
      emit(
        state.copyWith(
          status: PinUnlockStatus.lockedOut,
          attemptCount: lockout.attemptCount,
          lockoutUntil: lockout.lockoutUntil,
        ),
      );
    } else if (lockout.attemptCount > 0) {
      emit(state.copyWith(attemptCount: lockout.attemptCount));
    }
  }

  @override
  void onLockedOut(LockoutState lockout) {
    emit(
      state.copyWith(
        entry: '',
        status: PinUnlockStatus.lockedOut,
        attemptCount: lockout.attemptCount,
        lockoutUntil: lockout.lockoutUntil,
      ),
    );
  }

  @override
  void onAttemptFailed(LockoutState lockout) {
    emit(
      state.copyWith(
        status: PinUnlockStatus.error,
        attemptCount: lockout.attemptCount,
      ),
    );
  }

  @override
  void onLockoutError() {
    emit(state.copyWith(status: PinUnlockStatus.error));
  }

  @override
  void onLockoutCleared() {
    emit(
      state.copyWith(
        entry: '',
        status: PinUnlockStatus.idle,
        lockoutUntil: null,
      ),
    );
  }
}
