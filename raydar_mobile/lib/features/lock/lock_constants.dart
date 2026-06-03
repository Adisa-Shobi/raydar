/// Feature-wide constants for the app-lock / PIN flow.
class LockConstants {
  LockConstants._();

  /// Digits in a PIN. Changing this is the single source of truth for length.
  static const int pinLength = 6;

  /// How long the app may stay backgrounded before the lock re-engages.
  static const Duration backgroundLockLatency = Duration(seconds: 30);

  // ── Animation timings (shared across the PIN screens) ──

  /// Error shake on the PIN indicator.
  static const Duration shake = Duration(milliseconds: 360);

  /// Verifying / authenticating pulse on the PIN indicator.
  static const Duration pulse = Duration(milliseconds: 900);

  /// Keypad press-in (fast) and release (slightly slower) durations.
  static const Duration pressIn = Duration(milliseconds: 70);
  static const Duration pressOut = Duration(milliseconds: 120);

  /// Hold on success so the indicator settles before the overlay dismisses.
  static const Duration successDwell = Duration(milliseconds: 300);

  /// Delay before clearing a wrong-PIN error so the shake can play.
  static const Duration errorResetDelay = Duration(milliseconds: 700);
}
