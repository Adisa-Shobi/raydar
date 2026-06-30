import 'package:raydar_mobile/core/utils/copy_with_sentinel.dart';
import 'package:raydar_mobile/features/lock/cubit/lockout_status.dart';

enum ChangePinStep { verifyCurrent, create, confirm }

enum ChangePinStatus {
  idle,
  verifying,
  wrongCurrent,
  lockedOut,
  saving,
  mismatch,
  complete,
  error,
}

class ChangePinState with LockoutStatus {
  const ChangePinState({
    this.step = ChangePinStep.verifyCurrent,
    this.status = ChangePinStatus.idle,
    this.entry = '',
    this.firstNewPin = '',
    this.attemptCount = 0,
    this.lockoutUntil,
  });

  final ChangePinStep step;
  final ChangePinStatus status;
  final String entry;
  final String firstNewPin;
  final int attemptCount;
  @override
  final DateTime? lockoutUntil;

  bool get isBusy =>
      status == ChangePinStatus.verifying ||
      status == ChangePinStatus.saving ||
      status == ChangePinStatus.complete ||
      status == ChangePinStatus.lockedOut;

  ChangePinState copyWith({
    ChangePinStep? step,
    ChangePinStatus? status,
    String? entry,
    String? firstNewPin,
    int? attemptCount,
    Object? lockoutUntil = copyWithSentinel,
  }) {
    return ChangePinState(
      step: step ?? this.step,
      status: status ?? this.status,
      entry: entry ?? this.entry,
      firstNewPin: firstNewPin ?? this.firstNewPin,
      attemptCount: attemptCount ?? this.attemptCount,
      lockoutUntil: identical(lockoutUntil, copyWithSentinel)
          ? this.lockoutUntil
          : lockoutUntil as DateTime?,
    );
  }
}
