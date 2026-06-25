enum LoginStatus {
  initial,
  loading,
  success,
  failure,
  emailUnverified,
  pendingDeletion,
}

class LoginState {
  const LoginState({
    this.status = LoginStatus.initial,
    this.email = '',
    this.password = '',
    this.obscurePassword = true,
    this.errorMessage,
    this.pendingDeletionPurgeAt,
    this.pendingDeletionProvider,
  });

  final LoginStatus status;
  final String email;
  final String password;
  final bool obscurePassword;
  final String? errorMessage;
  final DateTime? pendingDeletionPurgeAt;
  final String? pendingDeletionProvider;

  bool get isFormValid => email.isNotEmpty && password.isNotEmpty;

  LoginState copyWith({
    LoginStatus? status,
    String? email,
    String? password,
    bool? obscurePassword,
    String? errorMessage,
    DateTime? pendingDeletionPurgeAt,
    String? pendingDeletionProvider,
  }) {
    return LoginState(
      status: status ?? this.status,
      email: email ?? this.email,
      password: password ?? this.password,
      obscurePassword: obscurePassword ?? this.obscurePassword,
      errorMessage: errorMessage,
      pendingDeletionPurgeAt:
          pendingDeletionPurgeAt ?? this.pendingDeletionPurgeAt,
      pendingDeletionProvider:
          pendingDeletionProvider ?? this.pendingDeletionProvider,
    );
  }
}
