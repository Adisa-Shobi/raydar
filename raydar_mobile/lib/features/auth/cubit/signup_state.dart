import 'package:raydar_mobile/features/auth/models/password_strength.dart';

class _Unset {
  const _Unset();
}

const _unset = _Unset();

enum SignupStatus { initial, loading, success, failure, pendingDeletion }

enum SignupStep { credentials, profile }

class SignupState {
  const SignupState({
    this.status = SignupStatus.initial,
    this.currentStep = SignupStep.profile,
    this.name = '',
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
  final SignupStep currentStep;
  final String name;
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

  bool get isCredentialsValid =>
      email.isNotEmpty && password.length >= 8 && password == confirmPassword;

  bool get isProfileValid => name.trim().isNotEmpty && agreedToTerms;

  SignupState copyWith({
    SignupStatus? status,
    SignupStep? currentStep,
    String? name,
    String? email,
    String? password,
    String? confirmPassword,
    bool? agreedToTerms,
    bool? obscurePassword,
    bool? obscureConfirmPassword,
    PasswordStrength? passwordStrength,
    Object? errorMessage = _unset,
    DateTime? pendingDeletionPurgeAt,
    String? pendingDeletionProvider,
  }) {
    return SignupState(
      status: status ?? this.status,
      currentStep: currentStep ?? this.currentStep,
      name: name ?? this.name,
      email: email ?? this.email,
      password: password ?? this.password,
      confirmPassword: confirmPassword ?? this.confirmPassword,
      agreedToTerms: agreedToTerms ?? this.agreedToTerms,
      obscurePassword: obscurePassword ?? this.obscurePassword,
      obscureConfirmPassword:
          obscureConfirmPassword ?? this.obscureConfirmPassword,
      passwordStrength: passwordStrength ?? this.passwordStrength,
      errorMessage: identical(errorMessage, _unset)
          ? this.errorMessage
          : errorMessage as String?,
      pendingDeletionPurgeAt:
          pendingDeletionPurgeAt ?? this.pendingDeletionPurgeAt,
      pendingDeletionProvider:
          pendingDeletionProvider ?? this.pendingDeletionProvider,
    );
  }
}
