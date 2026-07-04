enum AddSenderStatus {
  initial,
  submitting,
  scanning,
  success,
  scanFailed,
  failure,
}

class AddSenderState {
  const AddSenderState({
    this.status = AddSenderStatus.initial,
    this.providerName = '',
    this.emailPattern = '',
    this.errorMessage,
  });

  final AddSenderStatus status;
  final String providerName;
  final String emailPattern;
  final String? errorMessage;

  bool get isFormValid =>
      providerName.trim().isNotEmpty && emailPattern.trim().isNotEmpty;

  AddSenderState copyWith({
    AddSenderStatus? status,
    String? providerName,
    String? emailPattern,
    String? errorMessage,
  }) {
    return AddSenderState(
      status: status ?? this.status,
      providerName: providerName ?? this.providerName,
      emailPattern: emailPattern ?? this.emailPattern,
      errorMessage: errorMessage,
    );
  }
}
