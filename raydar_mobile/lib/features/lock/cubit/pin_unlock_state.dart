import 'package:raydar_mobile/core/utils/copy_with_sentinel.dart';
import 'package:raydar_mobile/features/lock/data/lockout.dart';

enum PinUnlockStatus {
  idle,
  verifying,
  error,
  biometricScanning,
  success,
  lockedOut,
}

class PinUnlockState {
  const PinUnlockState({
    this.entry = '',
    this.status = PinUnlockStatus.idle,
    this.attemptCount = 0,
    this.lockoutUntil,
  });

  final String entry;
  final PinUnlockStatus status;
  final int attemptCount;
  final DateTime? lockoutUntil;

  bool get isBusy =>
      status == PinUnlockStatus.verifying ||
      status == PinUnlockStatus.biometricScanning ||
      status == PinUnlockStatus.success ||
      status == PinUnlockStatus.lockedOut;

  bool get isLockedOut => isLockoutActive(lockoutUntil, now: defaultNow);

  Duration get remainingLockout {
    final until = lockoutUntil;
    if (until == null) return Duration.zero;
    final diff = until.toUtc().difference(defaultNow());
    return diff.isNegative ? Duration.zero : diff;
  }

  PinUnlockState copyWith({
    String? entry,
    PinUnlockStatus? status,
    int? attemptCount,
    Object? lockoutUntil = copyWithSentinel,
  }) {
    return PinUnlockState(
      entry: entry ?? this.entry,
      status: status ?? this.status,
      attemptCount: attemptCount ?? this.attemptCount,
      lockoutUntil: identical(lockoutUntil, copyWithSentinel)
          ? this.lockoutUntil
          : lockoutUntil as DateTime?,
    );
  }
}
