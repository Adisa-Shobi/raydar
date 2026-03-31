enum LoginStatus { initial, loading, success, failure, emailUnverified }

class LoginState {
  const LoginState({
    this.status = LoginStatus.initial,
    this.email = '',
    this.password = '',
    this.obscurePassword = true,
    this.errorMessage,
  });

  final LoginStatus status;
  final String email;
  final String password;
  final bool obscurePassword;
  final String? errorMessage;

  bool get isFormValid => email.isNotEmpty && password.isNotEmpty;

  LoginState copyWith({
    LoginStatus? status,
    String? email,
    String? password,
    bool? obscurePassword,
    String? errorMessage,
  }) {
    return LoginState(
      status: status ?? this.status,
      email: email ?? this.email,
      password: password ?? this.password,
      obscurePassword: obscurePassword ?? this.obscurePassword,
      errorMessage: errorMessage,
    );
  }
}
