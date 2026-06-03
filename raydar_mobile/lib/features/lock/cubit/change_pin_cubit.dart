import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/lock/cubit/change_pin_state.dart';
import 'package:raydar_mobile/features/lock/cubit/lockout_handler.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_entry.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';
import 'package:raydar_mobile/features/lock/lock_constants.dart';

/// Change-PIN flow: verify the current PIN (shares the unlock lockout schedule),
/// then create + confirm a new one.
class ChangePinCubit extends Cubit<ChangePinState>
    with LockoutHandler<ChangePinState> {
  ChangePinCubit({
    required LockRepository repository,
    int pinLength = LockConstants.pinLength,
  }) : _repository = repository,
       _pinLength = pinLength,
       super(const ChangePinState());

  final LockRepository _repository;
  final int _pinLength;

  int get pinLength => _pinLength;

  @override
  LockRepository get lockRepository => _repository;
  @override
  DateTime? get lockoutUntil => state.lockoutUntil;
  @override
  bool get isLockedOut => state.isLockedOut;

  Future<void> init() => hydrateLockout();

  void enterDigit(String digit) {
    if (_isInputBlocked()) return;
    final next = appendPinDigit(state.entry, digit, max: _pinLength);
    if (next == null) return;
    emit(state.copyWith(entry: next, status: ChangePinStatus.idle));
    if (next.length == _pinLength) _onComplete(next);
  }

  void deleteDigit() {
    if (_isInputBlocked()) return;
    final next = trimLastPinDigit(state.entry);
    if (next == null) return;
    emit(state.copyWith(entry: next, status: ChangePinStatus.idle));
  }

  bool _isInputBlocked() {
    return state.isBusy ||
        state.status == ChangePinStatus.wrongCurrent ||
        state.status == ChangePinStatus.mismatch;
  }

  void backToCreate() {
    if (state.step != ChangePinStep.confirm) return;
    emit(
      state.copyWith(
        step: ChangePinStep.create,
        entry: '',
        firstNewPin: '',
        status: ChangePinStatus.idle,
      ),
    );
  }

  Future<void> _onComplete(String pin) async {
    switch (state.step) {
      case ChangePinStep.verifyCurrent:
        await _verifyCurrent(pin);
      case ChangePinStep.create:
        emit(
          state.copyWith(
            step: ChangePinStep.confirm,
            firstNewPin: pin,
            entry: '',
            status: ChangePinStatus.idle,
          ),
        );
      case ChangePinStep.confirm:
        await _confirmNew(pin);
    }
  }

  Future<void> _verifyCurrent(String pin) async {
    emit(state.copyWith(status: ChangePinStatus.verifying));
    try {
      final ok = await _repository.verifyPin(pin);
      if (isClosed) return;
      if (ok) {
        await _repository.clearLockoutState();
        if (isClosed) return;
        cancelLockoutTimer();
        emit(
          state.copyWith(
            step: ChangePinStep.create,
            entry: '',
            status: ChangePinStatus.idle,
            attemptCount: 0,
            lockoutUntil: null,
          ),
        );
      } else {
        await recordFailure();
      }
    } catch (err, stack) {
      AppLogger.error('Change-PIN verify failed', err, stack);
      await recordFailure();
    }
  }

  Future<void> _confirmNew(String pin) async {
    if (pin != state.firstNewPin) {
      emit(state.copyWith(status: ChangePinStatus.mismatch));
      return;
    }
    emit(state.copyWith(status: ChangePinStatus.saving));
    try {
      await _repository.setPin(pin);
      if (isClosed) return;
      emit(state.copyWith(status: ChangePinStatus.complete));
    } catch (err, stack) {
      AppLogger.error('Change-PIN save failed', err, stack);
      if (isClosed) return;
      emit(state.copyWith(status: ChangePinStatus.error));
    }
  }

  /// Clears the transient error so the relevant step can be retried. Driven by
  /// the screen after the shake animation.
  void resetAfterError() {
    if (isClosed) return;
    if (state.status == ChangePinStatus.wrongCurrent) {
      emit(state.copyWith(entry: '', status: ChangePinStatus.idle));
    } else if (state.status == ChangePinStatus.mismatch) {
      emit(
        state.copyWith(
          entry: '',
          firstNewPin: '',
          step: ChangePinStep.create,
          status: ChangePinStatus.idle,
        ),
      );
    }
  }

  @override
  Future<void> close() {
    cancelLockoutTimer();
    return super.close();
  }

  // ── LockoutHandler hooks (failed current-PIN attempts) ──

  @override
  void onLockoutHydrated(LockoutState lockout) {
    if (lockout.isCurrentlyLocked) {
      emit(
        state.copyWith(
          status: ChangePinStatus.lockedOut,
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
        status: ChangePinStatus.lockedOut,
        attemptCount: lockout.attemptCount,
        lockoutUntil: lockout.lockoutUntil,
      ),
    );
  }

  @override
  void onAttemptFailed(LockoutState lockout) {
    emit(
      state.copyWith(
        status: ChangePinStatus.wrongCurrent,
        attemptCount: lockout.attemptCount,
      ),
    );
  }

  @override
  void onLockoutError() {
    emit(state.copyWith(status: ChangePinStatus.wrongCurrent));
  }

  @override
  void onLockoutCleared() {
    emit(
      state.copyWith(
        entry: '',
        status: ChangePinStatus.idle,
        lockoutUntil: null,
      ),
    );
  }
}
