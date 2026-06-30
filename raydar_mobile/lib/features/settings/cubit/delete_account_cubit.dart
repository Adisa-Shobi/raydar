import 'dart:async';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/settings/cubit/delete_account_state.dart';
import 'package:raydar_mobile/features/settings/data/account_repository.dart';

const _resendCooldown = 30;

class DeleteAccountCubit extends Cubit<DeleteAccountState> {
  DeleteAccountCubit({
    required AccountRepository repository,
    required AuthCubit authCubit,
    required bool hasPassword,
  }) : _repository = repository,
       _authCubit = authCubit,
       _hasPassword = hasPassword,
       super(const DeleteAccountState());

  final AccountRepository _repository;
  final AuthCubit _authCubit;
  final bool _hasPassword;
  Timer? _cooldownTimer;

  bool get hasPassword => _hasPassword;

  void passwordChanged(String value) {
    emit(state.copyWith(password: value, errorMessage: null));
  }

  void otpChanged(String value) {
    emit(state.copyWith(otp: value, errorMessage: null));
  }

  /// Resets the OTP field after a failed attempt without clearing the error message.
  void clearOtpInput() {
    emit(state.copyWith(otp: ''));
  }

  void togglePasswordVisibility() {
    emit(state.copyWith(obscurePassword: !state.obscurePassword));
  }

  Future<void> requestCode() async {
    if (state.resendCooldownSeconds > 0) return;
    emit(
      state.copyWith(
        status: DeleteAccountStatus.sendingCode,
        errorMessage: null,
      ),
    );
    try {
      await _repository.requestDeletionCode();
      emit(
        state.copyWith(
          status: DeleteAccountStatus.codeSent,
          resendCooldownSeconds: _resendCooldown,
        ),
      );
      _startCooldown();
    } on ApiException catch (e) {
      emit(
        state.copyWith(
          status: DeleteAccountStatus.initial,
          errorMessage: _errorMessage(e),
        ),
      );
    }
  }

  Future<void> deleteAccount() async {
    emit(
      state.copyWith(status: DeleteAccountStatus.loading, errorMessage: null),
    );
    try {
      final result = await _repository.deleteAccount(
        password: _hasPassword ? state.password : null,
        code: _hasPassword ? null : state.otp,
      );
      emit(
        state.copyWith(
          status: DeleteAccountStatus.success,
          purgeAt: result.purgeAt,
        ),
      );
    } on ApiException catch (e) {
      emit(
        state.copyWith(
          status: DeleteAccountStatus.failure,
          errorMessage: _errorMessage(e),
        ),
      );
      return;
    }
    unawaited(_authCubit.logout());
  }

  void _startCooldown() {
    _cooldownTimer?.cancel();
    _cooldownTimer = Timer.periodic(const Duration(seconds: 1), (_) {
      final remaining = state.resendCooldownSeconds - 1;
      if (remaining <= 0) {
        _cooldownTimer?.cancel();
        emit(state.copyWith(resendCooldownSeconds: 0));
      } else {
        emit(state.copyWith(resendCooldownSeconds: remaining));
      }
    });
  }

  String _errorMessage(ApiException e) {
    if (e.code == 'RATE_LIMITED') {
      return 'Too many attempts. Please try again later.';
    }
    return e.message;
  }

  @override
  Future<void> close() {
    _cooldownTimer?.cancel();
    return super.close();
  }
}
