enum DeleteAccountStatus {
  initial,
  sendingCode,
  codeSent,
  loading,
  success,
  failure,
}

class DeleteAccountState {
  const DeleteAccountState({
    this.status = DeleteAccountStatus.initial,
    this.password = '',
    this.otp = '',
    this.obscurePassword = true,
    this.errorMessage,
    this.purgeAt,
    this.resendCooldownSeconds = 0,
  });

  final DeleteAccountStatus status;
  final String password;
  final String otp;
  final bool obscurePassword;
  final String? errorMessage;
  final DateTime? purgeAt;
  final int resendCooldownSeconds;

  DeleteAccountState copyWith({
    DeleteAccountStatus? status,
    String? password,
    String? otp,
    bool? obscurePassword,
    String? errorMessage,
    DateTime? purgeAt,
    int? resendCooldownSeconds,
  }) {
    return DeleteAccountState(
      status: status ?? this.status,
      password: password ?? this.password,
      otp: otp ?? this.otp,
      obscurePassword: obscurePassword ?? this.obscurePassword,
      errorMessage: errorMessage,
      purgeAt: purgeAt ?? this.purgeAt,
      resendCooldownSeconds:
          resendCooldownSeconds ?? this.resendCooldownSeconds,
    );
  }
}
