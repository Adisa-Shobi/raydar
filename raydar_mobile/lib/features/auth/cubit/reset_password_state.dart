import 'package:raydar_mobile/features/auth/models/password_strength.dart';

enum ResetPasswordStatus { initial, loading, success, failure }

class ResetPasswordState {
  const ResetPasswordState({
    this.status = ResetPasswordStatus.initial,
    this.password = '',
    this.confirmPassword = '',
    this.obscurePassword = true,
    this.obscureConfirmPassword = true,
    this.passwordStrength = PasswordStrength.none,
    this.errorMessage,
  });

  final ResetPasswordStatus status;
  final String password;
  final String confirmPassword;
  final bool obscurePassword;
  final bool obscureConfirmPassword;
  final PasswordStrength passwordStrength;
  final String? errorMessage;

  bool get isFormValid => password.length >= 8 && password == confirmPassword;

  ResetPasswordState copyWith({
    ResetPasswordStatus? status,
    String? password,
    String? confirmPassword,
    bool? obscurePassword,
    bool? obscureConfirmPassword,
    PasswordStrength? passwordStrength,
    String? errorMessage,
  }) {
    return ResetPasswordState(
      status: status ?? this.status,
      password: password ?? this.password,
      confirmPassword: confirmPassword ?? this.confirmPassword,
      obscurePassword: obscurePassword ?? this.obscurePassword,
      obscureConfirmPassword:
          obscureConfirmPassword ?? this.obscureConfirmPassword,
      passwordStrength: passwordStrength ?? this.passwordStrength,
      errorMessage: errorMessage,
    );
  }
}
