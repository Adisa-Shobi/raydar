import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/auth/cubit/reset_password_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/models/password_strength.dart';

class ResetPasswordCubit extends Cubit<ResetPasswordState> {
  ResetPasswordCubit({
    required AuthRepository repository,
    required String resetToken,
  }) : _repository = repository,
       _resetToken = resetToken,
       super(const ResetPasswordState());

  final AuthRepository _repository;
  final String _resetToken;

  void passwordChanged(String value) {
    emit(
      state.copyWith(
        password: value,
        passwordStrength: PasswordStrength.calculate(value),
        status: state.status == ResetPasswordStatus.failure
            ? ResetPasswordStatus.initial
            : state.status,
      ),
    );
  }

  void confirmPasswordChanged(String value) {
    emit(
      state.copyWith(
        confirmPassword: value,
        status: state.status == ResetPasswordStatus.failure
            ? ResetPasswordStatus.initial
            : state.status,
      ),
    );
  }

  void togglePasswordVisibility() {
    emit(state.copyWith(obscurePassword: !state.obscurePassword));
  }

  void toggleConfirmPasswordVisibility() {
    emit(state.copyWith(obscureConfirmPassword: !state.obscureConfirmPassword));
  }

  Future<void> resetPassword() async {
    final error = _validate();
    if (error != null) {
      emit(
        state.copyWith(
          status: ResetPasswordStatus.failure,
          errorMessage: error,
        ),
      );
      return;
    }

    emit(state.copyWith(status: ResetPasswordStatus.loading));

    try {
      await _repository.resetPassword(
        resetToken: _resetToken,
        newPassword: state.password,
      );
      emit(state.copyWith(status: ResetPasswordStatus.success));
    } on ApiException catch (e) {
      emit(
        state.copyWith(
          status: ResetPasswordStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  String? _validate() {
    if (state.password.isEmpty) return 'Password is required.';
    if (state.password.length < 8) {
      return 'Password must be at least 8 characters.';
    }
    if (state.password != state.confirmPassword) {
      return 'Passwords do not match.';
    }
    return null;
  }
}
