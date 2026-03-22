import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/auth/cubit/forgot_password_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';

class ForgotPasswordCubit extends Cubit<ForgotPasswordState> {
  ForgotPasswordCubit({required AuthRepository repository})
    : _repository = repository,
      super(const ForgotPasswordState());

  final AuthRepository _repository;
  Timer? _resendTimer;

  void emailChanged(String email) {
    emit(
      state.copyWith(
        email: email,
        status: state.status == ForgotPasswordStatus.failure
            ? ForgotPasswordStatus.initial
            : state.status,
      ),
    );
  }

  Future<void> requestReset() async {
    if (!state.isEmailValid) {
      emit(
        state.copyWith(
          status: ForgotPasswordStatus.failure,
          errorMessage: 'Enter a valid email address.',
        ),
      );
      return;
    }

    emit(state.copyWith(status: ForgotPasswordStatus.sending));

    try {
      await _repository.requestPasswordReset(email: state.email.trim());
      emit(
        state.copyWith(
          status: ForgotPasswordStatus.codeSent,
          resendCooldown: 60,
          codeSent: true,
        ),
      );
      _startCountdown();
    } on ApiException catch (e) {
      emit(
        state.copyWith(
          status: ForgotPasswordStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  Future<void> resendCode() async {
    if (!state.canResend) return;

    emit(state.copyWith(isResending: true));

    try {
      await _repository.requestPasswordReset(email: state.email.trim());
      emit(state.copyWith(isResending: false, resendCooldown: 60));
      _startCountdown();
    } on ApiException catch (e) {
      emit(
        state.copyWith(
          isResending: false,
          status: ForgotPasswordStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  Future<void> verifyCode(String code) async {
    if (code.length != 6 || state.status == ForgotPasswordStatus.verifying) {
      return;
    }

    emit(state.copyWith(status: ForgotPasswordStatus.verifying));

    try {
      final token = await _repository.verifyResetPin(
        email: state.email.trim(),
        code: code,
      );
      emit(
        state.copyWith(
          status: ForgotPasswordStatus.verified,
          resetToken: token,
        ),
      );
    } on ApiException catch (e) {
      emit(
        state.copyWith(
          status: ForgotPasswordStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  void goBackToEmail() {
    _resendTimer?.cancel();
    emit(ForgotPasswordState(email: state.email));
  }

  void _startCountdown() {
    _resendTimer?.cancel();
    _resendTimer = Timer.periodic(const Duration(seconds: 1), (_) {
      if (state.resendCooldown <= 1) {
        _resendTimer?.cancel();
        emit(state.copyWith(resendCooldown: 0));
      } else {
        emit(state.copyWith(resendCooldown: state.resendCooldown - 1));
      }
    });
  }

  @override
  Future<void> close() {
    _resendTimer?.cancel();
    return super.close();
  }
}
