import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/auth/cubit/email_verification_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';

class EmailVerificationCubit extends Cubit<EmailVerificationState> {
  EmailVerificationCubit({
    required AuthRepository repository,
    required String email,
  }) : _repository = repository,
       super(EmailVerificationState(email: email)) {
    _startCountdown();
  }

  final AuthRepository _repository;
  Timer? _resendTimer;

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

  Future<void> verifyEmail(String code) async {
    if (code.length != 6 || state.status == EmailVerificationStatus.loading) {
      return;
    }

    emit(state.copyWith(status: EmailVerificationStatus.loading));

    try {
      await _repository.verifyEmail(email: state.email, code: code);
      emit(state.copyWith(status: EmailVerificationStatus.success));
    } on ApiException catch (e) {
      emit(
        state.copyWith(
          status: EmailVerificationStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  Future<void> resendCode() async {
    if (!state.canResend) return;

    emit(state.copyWith(isResending: true));

    try {
      await _repository.resendVerification(email: state.email);
      emit(state.copyWith(isResending: false, resendCooldown: 60));
      _startCountdown();
    } on ApiException catch (e) {
      emit(
        state.copyWith(
          isResending: false,
          status: EmailVerificationStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  @override
  Future<void> close() {
    _resendTimer?.cancel();
    return super.close();
  }
}
