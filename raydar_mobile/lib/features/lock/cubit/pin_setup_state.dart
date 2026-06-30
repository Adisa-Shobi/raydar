enum PinSetupStep { create, confirm }

enum PinSetupStatus { idle, mismatch, saving, complete, error }

class PinSetupState {
  const PinSetupState({
    this.step = PinSetupStep.create,
    this.firstPin = '',
    this.entry = '',
    this.status = PinSetupStatus.idle,
    this.errorMessage,
  });

  final PinSetupStep step;
  final String firstPin;
  final String entry;
  final PinSetupStatus status;
  final String? errorMessage;

  PinSetupState copyWith({
    PinSetupStep? step,
    String? firstPin,
    String? entry,
    PinSetupStatus? status,
    String? errorMessage,
    bool clearError = false,
  }) {
    return PinSetupState(
      step: step ?? this.step,
      firstPin: firstPin ?? this.firstPin,
      entry: entry ?? this.entry,
      status: status ?? this.status,
      errorMessage: clearError ? null : errorMessage ?? this.errorMessage,
    );
  }
}
