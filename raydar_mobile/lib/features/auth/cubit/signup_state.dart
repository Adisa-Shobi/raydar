import 'package:raydar_mobile/features/auth/models/password_strength.dart';

enum SignupStatus { initial, loading, success, failure, pendingDeletion }

class SignupState {
  const SignupState({
    this.status = SignupStatus.initial,
    this.email = '',
    this.password = '',
    this.confirmPassword = '',
    this.agreedToTerms = false,
    this.obscurePassword = true,
    this.obscureConfirmPassword = true,
    this.passwordStrength = PasswordStrength.none,
    this.errorMessage,
    this.pendingDeletionPurgeAt,
    this.pendingDeletionProvider,
  });

  final SignupStatus status;
  final String email;
  final String password;
  final String confirmPassword;
  final bool agreedToTerms;
  final bool obscurePassword;
  final bool obscureConfirmPassword;
  final PasswordStrength passwordStrength;
  final String? errorMessage;
  final DateTime? pendingDeletionPurgeAt;
  final String? pendingDeletionProvider;

  bool get isFormValid =>
      email.isNotEmpty &&
      password.length >= 8 &&
      password == confirmPassword &&
      agreedToTerms;

  SignupState copyWith({
    SignupStatus? status,
    String? email,
    String? password,
    String? confirmPassword,
    bool? agreedToTerms,
    bool? obscurePassword,
    bool? obscureConfirmPassword,
    PasswordStrength? passwordStrength,
    String? errorMessage,
    DateTime? pendingDeletionPurgeAt,
    String? pendingDeletionProvider,
  }) {
    return SignupState(
      status: status ?? this.status,
      email: email ?? this.email,
      password: password ?? this.password,
      confirmPassword: confirmPassword ?? this.confirmPassword,
      agreedToTerms: agreedToTerms ?? this.agreedToTerms,
      obscurePassword: obscurePassword ?? this.obscurePassword,
      obscureConfirmPassword:
          obscureConfirmPassword ?? this.obscureConfirmPassword,
      passwordStrength: passwordStrength ?? this.passwordStrength,
      errorMessage: errorMessage,
      pendingDeletionPurgeAt:
          pendingDeletionPurgeAt ?? this.pendingDeletionPurgeAt,
      pendingDeletionProvider:
          pendingDeletionProvider ?? this.pendingDeletionProvider,
    );
  }
}
