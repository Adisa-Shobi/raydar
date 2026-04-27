import 'package:raydar_mobile/features/lock/services/biometric_service.dart';

class LockState {
  const LockState({
    this.isReady = false,
    this.hasPin = false,
    this.isUnlocked = false,
    this.biometric = BiometricKind.none,
    this.biometricEnabled = false,
  });

  final bool isReady;
  final bool hasPin;
  final bool isUnlocked;
  final BiometricKind biometric;
  final bool biometricEnabled;

  bool get biometricAvailable => biometric != BiometricKind.none;

  LockState copyWith({
    bool? isReady,
    bool? hasPin,
    bool? isUnlocked,
    BiometricKind? biometric,
    bool? biometricEnabled,
  }) {
    return LockState(
      isReady: isReady ?? this.isReady,
      hasPin: hasPin ?? this.hasPin,
      isUnlocked: isUnlocked ?? this.isUnlocked,
      biometric: biometric ?? this.biometric,
      biometricEnabled: biometricEnabled ?? this.biometricEnabled,
    );
  }
}
