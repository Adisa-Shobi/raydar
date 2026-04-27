import 'package:flutter/services.dart';
import 'package:local_auth/local_auth.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';

enum BiometricKind { none, faceId, fingerprint, other }

class BiometricService {
  BiometricService({LocalAuthentication? auth})
    : _auth = auth ?? LocalAuthentication();

  final LocalAuthentication _auth;

  Future<bool> canCheck() async {
    try {
      final supported = await _auth.isDeviceSupported();
      if (!supported) return false;
      return await _auth.canCheckBiometrics;
    } on PlatformException catch (err, stack) {
      AppLogger.warning('BiometricService.canCheck failed: $err\n$stack');
      return false;
    }
  }

  Future<BiometricKind> primaryKind() async {
    try {
      final list = await _auth.getAvailableBiometrics();
      if (list.contains(BiometricType.face)) return BiometricKind.faceId;
      if (list.contains(BiometricType.fingerprint)) {
        return BiometricKind.fingerprint;
      }
      if (list.isNotEmpty) return BiometricKind.other;
      return BiometricKind.none;
    } on PlatformException catch (err, stack) {
      AppLogger.warning('BiometricService.primaryKind failed: $err\n$stack');
      return BiometricKind.none;
    }
  }

  Future<bool> authenticate({required String reason}) async {
    try {
      return await _auth.authenticate(
        localizedReason: reason,
        biometricOnly: true,
        persistAcrossBackgrounding: true,
      );
    } on PlatformException catch (err, stack) {
      AppLogger.warning('BiometricService.authenticate failed: $err\n$stack');
      return false;
    }
  }
}
