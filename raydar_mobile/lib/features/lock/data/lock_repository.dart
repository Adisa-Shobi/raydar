import 'dart:convert';
import 'dart:math';
import 'dart:typed_data';

import 'package:raydar_mobile/core/storage/secure_storage_service.dart';
import 'package:raydar_mobile/features/lock/data/lockout.dart';
import 'package:raydar_mobile/features/lock/data/pbkdf2_hasher.dart';
import 'package:raydar_mobile/features/lock/services/biometric_service.dart';

class LockRepository {
  LockRepository({
    required SecureStorageService storage,
    required BiometricService biometric,
    Pbkdf2Hasher? hasher,
    Random? random,
    DateTime Function()? now,
    int? lockoutThreshold,
    List<Duration>? lockoutSchedule,
  }) : _storage = storage,
       _biometric = biometric,
       _hasher = hasher ?? const Pbkdf2Hasher(),
       _random = random ?? Random.secure(),
       _now = now ?? defaultNow,
       _lockoutThreshold = lockoutThreshold ?? defaultLockoutAttemptThreshold,
       _lockoutSchedule = lockoutSchedule ?? defaultLockoutSchedule;

  final SecureStorageService _storage;
  final BiometricService _biometric;
  final Pbkdf2Hasher _hasher;
  final Random _random;
  final DateTime Function() _now;
  final int _lockoutThreshold;
  final List<Duration> _lockoutSchedule;

  static const int _saltBytes = 16;
  // Modest by design: a 6-digit PIN is a 10^6 space, so iteration count adds no
  // real brute-force resistance — secure storage + the lockout schedule are the
  // actual defenses. Tuned for a sub-second check on the slowest path (iOS
  // background isolate). The salt only avoids storing the raw PIN.
  static const int _hashIterations = 15000;
  static const int _hashBits = 256;

  static const int defaultLockoutAttemptThreshold = 5;
  static const List<Duration> defaultLockoutSchedule = [
    Duration(seconds: 30),
    Duration(minutes: 5),
    Duration(minutes: 30),
    Duration(hours: 1),
    Duration(hours: 24),
  ];

  int get lockoutThreshold => _lockoutThreshold;

  Future<bool> hasPin() => _storage.hasPin();

  Future<void> setPin(String pin) async {
    final salt = _generateSalt();
    final hash = await _hash(pin, salt, _hashIterations);
    await _storage.savePinData(
      PinData(
        hash: base64.encode(hash),
        salt: base64.encode(salt),
        iterations: _hashIterations,
      ),
    );
  }

  Future<bool> verifyPin(String pin) async {
    final data = await _storage.getPinData();
    if (data == null) return false;
    // Hash with the iteration count this PIN was stored under so changing the
    // default never strands an existing PIN.
    // Corrupt storage → treat as non-match, not as a thrown exception.
    final List<int> saltBytes;
    final List<int> hashBytes;
    try {
      saltBytes = base64.decode(data.salt);
      hashBytes = base64.decode(data.hash);
    } on FormatException {
      return false;
    }
    final candidate = await _hash(pin, saltBytes, data.iterations);
    return _constantTimeEquals(candidate, hashBytes);
  }

  Future<void> clearPin() => _storage.clearPin();

  Future<void> setBiometricEnabled(bool enabled) =>
      _storage.setBiometricEnabled(enabled);

  Future<bool> getBiometricEnabled() => _storage.getBiometricEnabled();

  Future<bool> authenticateWithBiometric({required String reason}) =>
      _biometric.authenticate(reason: reason);

  /// Snapshot the current biometric enrollment state. Call when the user
  /// enables biometrics so future changes can be detected.
  Future<void> rememberBiometricState() => _biometric.rememberEnrollment();

  /// False when the device's enrolled biometrics changed since the user opted
  /// in (e.g. a new fingerprint was added). Degrades to true (valid) when the
  /// state can't be determined so we never lock a user out spuriously.
  Future<bool> isBiometricStateValid() async {
    return !await _biometric.enrollmentChanged();
  }

  /// Turn biometrics off — the user must re-authenticate with their PIN and
  /// opt back in.
  Future<void> disableBiometric() => _storage.setBiometricEnabled(false);

  Future<LockoutState> getLockoutState() async {
    final count = await _storage.getPinAttemptCount();
    final until = await _storage.getPinLockoutUntil();
    return LockoutState(attemptCount: count, lockoutUntil: until, now: _now);
  }

  Future<LockoutState> recordFailedAttempt() async {
    final current = await _storage.getPinAttemptCount();
    final next = current + 1;
    await _storage.setPinAttemptCount(next);

    DateTime? lockoutUntil;
    if (next >= _lockoutThreshold) {
      final index = (next - _lockoutThreshold).clamp(
        0,
        _lockoutSchedule.length - 1,
      );
      lockoutUntil = _now().add(_lockoutSchedule[index]);
      await _storage.setPinLockoutUntil(lockoutUntil);
    }

    return LockoutState(
      attemptCount: next,
      lockoutUntil: lockoutUntil,
      now: _now,
    );
  }

  Future<void> clearLockoutState() => _storage.clearPinAttemptState();

  Uint8List _generateSalt() {
    final bytes = Uint8List(_saltBytes);
    for (var i = 0; i < _saltBytes; i++) {
      bytes[i] = _random.nextInt(256);
    }
    return bytes;
  }

  Future<List<int>> _hash(String pin, List<int> salt, int iterations) {
    return _hasher.derive(
      pin: pin,
      salt: salt,
      iterations: iterations,
      bits: _hashBits,
    );
  }

  bool _constantTimeEquals(List<int> a, List<int> b) {
    if (a.length != b.length) return false;
    var diff = 0;
    for (var i = 0; i < a.length; i++) {
      diff |= a[i] ^ b[i];
    }
    return diff == 0;
  }
}

class LockoutState {
  const LockoutState({
    this.attemptCount = 0,
    this.lockoutUntil,
    this.now = defaultNow,
  });

  final int attemptCount;
  final DateTime? lockoutUntil;
  final DateTime Function() now;

  bool get isCurrentlyLocked => isLockoutActive(lockoutUntil, now: now);
}
