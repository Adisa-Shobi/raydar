import 'package:raydar_mobile/features/lock/data/lockout.dart';

/// Shared lockout getters for PIN-entry states. Implementers expose
/// [lockoutUntil]; this derives [isLockedOut], so each state doesn't re-implement it.
mixin LockoutStatus {
  DateTime? get lockoutUntil;

  bool get isLockedOut => isLockoutActive(lockoutUntil, now: defaultNow);
}
