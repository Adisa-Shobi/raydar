import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';
import 'package:raydar_mobile/features/lock/data/lockout.dart';

/// Shared lockout orchestration for PIN-entry cubits: hydrating persisted
/// lockout, recording failed attempts, and the auto-clear timer (including the
/// "extended while waiting" race). Each cubit has its own status enum, so it
/// wires the transitions through the hook methods below.
mixin LockoutHandler<S> on Cubit<S> {
  Timer? _lockoutTimer;

  // ── Hooks the host cubit provides ──
  LockRepository get lockRepository;
  DateTime? get lockoutUntil;
  bool get isLockedOut;

  /// Emit the initial state for a freshly-loaded lockout (locked, or just an
  /// attempt count).
  void onLockoutHydrated(LockoutState lockout);

  /// Emit the locked-out state after attempts crossed the threshold.
  void onLockedOut(LockoutState lockout);

  /// Emit the wrong-PIN / error state for a failed-but-not-locked attempt.
  void onAttemptFailed(LockoutState lockout);

  /// Emit the generic error state when recording the attempt itself failed.
  void onLockoutError();

  /// Emit the idle state once an active lockout has elapsed.
  void onLockoutCleared();

  /// Load any persisted lockout and resume the timer if still active.
  Future<void> hydrateLockout() async {
    try {
      final lockout = await lockRepository.getLockoutState();
      if (isClosed) return;
      onLockoutHydrated(lockout);
      if (lockout.isCurrentlyLocked) startLockoutTimer();
    } catch (err, stack) {
      AppLogger.warning('hydrateLockout failed: $err\n$stack');
    }
  }

  /// Record a failed attempt, then transition to locked-out or error.
  /// A storage fault still surfaces as an error so the lockout isn't skirtable.
  Future<void> recordFailure() async {
    final LockoutState next;
    try {
      next = await lockRepository.recordFailedAttempt();
    } catch (err, stack) {
      AppLogger.warning('recordFailedAttempt failed: $err\n$stack');
      if (!isClosed) onLockoutError();
      return;
    }
    if (isClosed) return;
    if (next.isCurrentlyLocked) {
      onLockedOut(next);
      startLockoutTimer();
    } else {
      onAttemptFailed(next);
    }
  }

  void startLockoutTimer() {
    _lockoutTimer?.cancel();
    final until = lockoutUntil;
    if (until == null) return;
    final remaining = until.toUtc().difference(defaultNow());
    if (remaining <= Duration.zero) return;
    _lockoutTimer = Timer(remaining + const Duration(milliseconds: 50), () {
      if (isClosed) return;
      if (isLockedOut) {
        // Another failure extended the lockout while we waited.
        startLockoutTimer();
        return;
      }
      onLockoutCleared();
    });
  }

  void cancelLockoutTimer() => _lockoutTimer?.cancel();
}
