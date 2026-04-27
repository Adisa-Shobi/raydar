import 'dart:convert';
import 'dart:math';
import 'dart:typed_data';

import 'package:cryptography/cryptography.dart';
import 'package:raydar_mobile/core/storage/secure_storage_service.dart';
import 'package:raydar_mobile/features/lock/data/lockout.dart';
import 'package:raydar_mobile/features/lock/services/biometric_service.dart';

class LockRepository {
  LockRepository({
    required SecureStorageService storage,
    required BiometricService biometric,
    Random? random,
    DateTime Function()? now,
    int? lockoutThreshold,
    List<Duration>? lockoutSchedule,
  }) : _storage = storage,
       _biometric = biometric,
       _random = random ?? Random.secure(),
       _now = now ?? defaultNow,
       _lockoutThreshold = lockoutThreshold ?? defaultLockoutAttemptThreshold,
       _lockoutSchedule = lockoutSchedule ?? defaultLockoutSchedule;

  final SecureStorageService _storage;
  final BiometricService _biometric;
  final Random _random;
  final DateTime Function() _now;
  final int _lockoutThreshold;
  final List<Duration> _lockoutSchedule;

  static const int _saltBytes = 16;
  // OWASP 2023 guidance for PBKDF2-SHA256.
  static const int _hashIterations = 600000;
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
    final hash = await _hash(pin, salt);
    await _storage.savePinHash(
      hash: base64.encode(hash),
      salt: base64.encode(salt),
    );
  }

  Future<bool> verifyPin(String pin) async {
    final storedHash = await _storage.getPinHash();
    final storedSalt = await _storage.getPinSalt();
    if (storedHash == null || storedSalt == null) return false;
    // Corrupt storage → treat as non-match, not as a thrown exception.
    final List<int> saltBytes;
    final List<int> hashBytes;
    try {
      saltBytes = base64.decode(storedSalt);
      hashBytes = base64.decode(storedHash);
    } on FormatException {
      return false;
    }
    final candidate = await _hash(pin, saltBytes);
    return _constantTimeEquals(candidate, hashBytes);
  }

  Future<void> clearPin() => _storage.clearPin();

  Future<void> setBiometricEnabled(bool enabled) =>
      _storage.setBiometricEnabled(enabled);

  Future<bool> getBiometricEnabled() => _storage.getBiometricEnabled();

  Future<bool> authenticateWithBiometric({required String reason}) =>
      _biometric.authenticate(reason: reason);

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

  Future<List<int>> _hash(String pin, List<int> salt) async {
    final pbkdf2 = Pbkdf2(
      macAlgorithm: Hmac.sha256(),
      iterations: _hashIterations,
      bits: _hashBits,
    );
    final key = await pbkdf2.deriveKey(
      secretKey: SecretKey(utf8.encode(pin)),
      nonce: salt,
    );
    return key.extractBytes();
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
