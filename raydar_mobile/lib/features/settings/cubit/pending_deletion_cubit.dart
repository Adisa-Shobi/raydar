import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/data/social_auth_service.dart';
import 'package:raydar_mobile/features/settings/cubit/pending_deletion_state.dart';

class PendingDeletionCubit extends Cubit<PendingDeletionState> {
  PendingDeletionCubit({
    required AuthRepository repository,
    required AuthCubit authCubit,
    required SocialAuthService socialAuthService,
  }) : _repository = repository,
       _authCubit = authCubit,
       _socialAuthService = socialAuthService,
       super(const PendingDeletionState());

  final AuthRepository _repository;
  final AuthCubit _authCubit;
  final SocialAuthService _socialAuthService;

  void passwordChanged(String value) {
    emit(state.copyWith(password: value, errorMessage: null));
  }

  void togglePasswordVisibility() {
    emit(state.copyWith(obscurePassword: !state.obscurePassword));
  }

  void showPasswordField() {
    emit(state.copyWith(showPasswordField: true));
  }

  Future<void> restoreWithPassword(String email) async {
    if (state.password.isEmpty) return;
    emit(
      state.copyWith(status: PendingDeletionStatus.loading, errorMessage: null),
    );
    try {
      final user = await _repository.reactivate(
        email: email,
        password: state.password,
      );
      _authCubit.onAuthenticated(user);
      emit(state.copyWith(status: PendingDeletionStatus.success));
    } on ApiException catch (e) {
      emit(
        state.copyWith(
          status: PendingDeletionStatus.failure,
          errorMessage: e.message,
          password: '',
        ),
      );
    } catch (e, stackTrace) {
      _handleUnknownError(e, stackTrace, 'Reactivation with password failed');
    }
  }

  Future<void> restoreWithSocial(String providerName) async {
    emit(
      state.copyWith(status: PendingDeletionStatus.loading, errorMessage: null),
    );
    try {
      final provider = SocialProvider.values.byName(providerName);
      final result = await _socialAuthService.getAuthCode(provider);

      final user = await _repository.socialLogin(
        provider: providerName,
        code: result.authCode,
        idToken: result.idToken,
        reactivate: true,
      );

      _authCubit.onAuthenticated(user);
      emit(state.copyWith(status: PendingDeletionStatus.success));
    } on SocialAuthCanceledException {
      emit(state.copyWith(status: PendingDeletionStatus.initial));
    } on ApiException catch (e) {
      emit(
        state.copyWith(
          status: PendingDeletionStatus.failure,
          errorMessage: e.message,
          password: '',
        ),
      );
    } catch (e, stackTrace) {
      _handleUnknownError(e, stackTrace, 'Social reactivation failed');
    }
  }

  void _handleUnknownError(Object e, StackTrace stackTrace, String logMessage) {
    AppLogger.error(logMessage, e, stackTrace);
    emit(
      state.copyWith(
        status: PendingDeletionStatus.failure,
        errorMessage: 'Sign-in failed. Please try again.',
        password: '',
      ),
    );
  }

  Future<void> keepDeleting() async {
    await _authCubit.logout();
  }
}
