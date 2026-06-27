class _Unset {
  const _Unset();
}

const _unset = _Unset();

enum PendingDeletionStatus { initial, loading, success, failure }

class PendingDeletionState {
  const PendingDeletionState({
    this.status = PendingDeletionStatus.initial,
    this.errorMessage,
    this.password = '',
    this.obscurePassword = true,
    this.showPasswordField = false,
  });

  final PendingDeletionStatus status;
  final String? errorMessage;
  final String password;
  final bool obscurePassword;
  final bool showPasswordField;

  PendingDeletionState copyWith({
    PendingDeletionStatus? status,
    Object? errorMessage = _unset,
    String? password,
    bool? obscurePassword,
    bool? showPasswordField,
  }) {
    return PendingDeletionState(
      status: status ?? this.status,
      errorMessage: identical(errorMessage, _unset)
          ? this.errorMessage
          : errorMessage as String?,
      password: password ?? this.password,
      obscurePassword: obscurePassword ?? this.obscurePassword,
      showPasswordField: showPasswordField ?? this.showPasswordField,
    );
  }
}
