import 'package:flutter/services.dart';
import 'package:flutter_biometric_change_detector/flutter_biometric_change_detector.dart';
import 'package:flutter_biometric_change_detector/status_enum.dart';
import 'package:local_auth/local_auth.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';

enum BiometricKind { none, faceId, fingerprint, other }

class BiometricService {
  BiometricService({LocalAuthentication? auth})
    : _auth = auth ?? LocalAuthentication();

  final LocalAuthentication _auth;

  /// Establish the enrollment baseline (called when the user enables biometrics)
  /// so a later change can be detected. Backed by flutter_biometric_change_detector
  /// (iOS `evaluatedPolicyDomainState`, Android Keystore invalidation).
  Future<void> rememberEnrollment() async {
    try {
      await FlutterBiometricChangeDetector.checkBiometric();
    } catch (err, stack) {
      AppLogger.warning('rememberEnrollment failed: $err\n$stack');
    }
  }

  /// True when the device's enrolled biometrics changed since the baseline
  /// (a new face/fingerprint was added). Only `CHANGED` triggers — transient
  /// `INVALID`/null states degrade to "unchanged" to avoid spurious lockouts.
  Future<bool> enrollmentChanged() async {
    try {
      final status = await FlutterBiometricChangeDetector.checkBiometric();
      return status == AuthChangeStatus.CHANGED;
    } catch (err, stack) {
      AppLogger.warning('enrollmentChanged failed: $err\n$stack');
      return false;
    }
  }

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
