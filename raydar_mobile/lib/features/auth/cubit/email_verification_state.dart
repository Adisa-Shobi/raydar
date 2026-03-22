enum EmailVerificationStatus { initial, loading, success, failure }

class EmailVerificationState {
  const EmailVerificationState({
    this.status = EmailVerificationStatus.initial,
    this.email = '',
    this.resendCooldown = 60,
    this.isResending = false,
    this.errorMessage,
  });

  final EmailVerificationStatus status;
  final String email;
  final int resendCooldown;
  final bool isResending;
  final String? errorMessage;

  bool get canResend => resendCooldown == 0 && !isResending;

  EmailVerificationState copyWith({
    EmailVerificationStatus? status,
    String? email,
    int? resendCooldown,
    bool? isResending,
    String? errorMessage,
  }) {
    return EmailVerificationState(
      status: status ?? this.status,
      email: email ?? this.email,
      resendCooldown: resendCooldown ?? this.resendCooldown,
      isResending: isResending ?? this.isResending,
      errorMessage: errorMessage,
    );
  }
}
