import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_state.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';
import 'package:raydar_mobile/features/lock/services/biometric_service.dart';

class LockCubit extends Cubit<LockState> {
  LockCubit({
    required LockRepository repository,
    required BiometricService biometric,
  }) : _repository = repository,
       _biometric = biometric,
       super(const LockState());

  final LockRepository _repository;
  final BiometricService _biometric;

  Future<void> load() async {
    try {
      final hasPin = await _repository.hasPin();
      var biometricEnabled = await _repository.getBiometricEnabled();
      // Re-enrollment guard: if the device's biometrics changed, drop the
      // opt-in so a newly added face/fingerprint can't unlock — PIN only.
      if (biometricEnabled && !await _repository.isBiometricStateValid()) {
        await _repository.disableBiometric();
        biometricEnabled = false;
      }
      final canCheck = await _biometric.canCheck();
      final kind = canCheck
          ? await _biometric.primaryKind()
          : BiometricKind.none;
      if (isClosed) return;
      emit(
        state.copyWith(
          isReady: true,
          hasPin: hasPin,
          biometric: kind,
          biometricEnabled: biometricEnabled,
        ),
      );
    } catch (err, stack) {
      AppLogger.error('LockCubit.load failed', err, stack);
      if (isClosed) return;
      // Mark ready with safe defaults so the splash doesn't hang on max-wait.
      emit(state.copyWith(isReady: true));
    }
  }

  /// Re-check the biometric enrollment state (e.g. when the lock screen appears
  /// on resume). Disables biometrics if the enrollment changed.
  Future<void> revalidateBiometric() async {
    if (!state.biometricEnabled) return;
    try {
      if (await _repository.isBiometricStateValid()) return;
      await _repository.disableBiometric();
      if (isClosed) return;
      emit(state.copyWith(biometricEnabled: false));
    } catch (err, stack) {
      AppLogger.warning('revalidateBiometric failed: $err\n$stack');
    }
  }

  void onPinSet({required bool biometricEnabled}) {
    emit(state.copyWith(hasPin: true, biometricEnabled: biometricEnabled));
  }

  void onPinCleared() {
    emit(state.copyWith(hasPin: false, biometricEnabled: false));
  }
}
