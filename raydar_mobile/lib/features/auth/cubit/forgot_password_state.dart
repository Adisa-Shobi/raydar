import 'package:raydar_mobile/core/utils/validators.dart';

enum ForgotPasswordStatus {
  initial,
  sending,
  codeSent,
  verifying,
  verified,
  failure,
}

class ForgotPasswordState {
  const ForgotPasswordState({
    this.status = ForgotPasswordStatus.initial,
    this.email = '',
    this.resendCooldown = 0,
    this.isResending = false,
    this.codeSent = false,
    this.resetToken,
    this.errorMessage,
  });

  final ForgotPasswordStatus status;
  final String email;
  final int resendCooldown;
  final bool isResending;
  final bool codeSent;
  final String? resetToken;
  final String? errorMessage;

  bool get isEmailValid =>
      email.trim().isNotEmpty && Validators.isValidEmail(email.trim());

  bool get canResend => resendCooldown == 0 && !isResending;

  ForgotPasswordState copyWith({
    ForgotPasswordStatus? status,
    String? email,
    int? resendCooldown,
    bool? isResending,
    bool? codeSent,
    String? resetToken,
    String? errorMessage,
  }) {
    return ForgotPasswordState(
      status: status ?? this.status,
      email: email ?? this.email,
      resendCooldown: resendCooldown ?? this.resendCooldown,
      isResending: isResending ?? this.isResending,
      codeSent: codeSent ?? this.codeSent,
      resetToken: resetToken ?? this.resetToken,
      errorMessage: errorMessage,
    );
  }
}
