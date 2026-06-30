import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/core/utils/validators.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/login_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/data/social_auth_service.dart';

class LoginCubit extends Cubit<LoginState> {
  LoginCubit({
    required AuthRepository repository,
    required AuthCubit authCubit,
    required SocialAuthService socialAuthService,
  }) : _repository = repository,
       _authCubit = authCubit,
       _socialAuthService = socialAuthService,
       super(const LoginState());

  final AuthRepository _repository;
  final AuthCubit _authCubit;
  final SocialAuthService _socialAuthService;

  void emailChanged(String value) {
    emit(state.copyWith(email: value, status: LoginStatus.initial));
  }

  void passwordChanged(String value) {
    emit(state.copyWith(password: value, status: LoginStatus.initial));
  }

  void togglePasswordVisibility() {
    emit(state.copyWith(obscurePassword: !state.obscurePassword));
  }

  Future<void> login() async {
    final error = _validate();
    if (error != null) {
      emit(state.copyWith(status: LoginStatus.failure, errorMessage: error));
      return;
    }

    emit(state.copyWith(status: LoginStatus.loading));

    try {
      final user = await _repository.login(
        email: state.email.trim(),
        password: state.password,
      );
      _authCubit.onAuthenticated(user);
      emit(state.copyWith(status: LoginStatus.success));
    } on ForbiddenException {
      emit(state.copyWith(status: LoginStatus.emailUnverified));
    } on AccountPendingDeletionException catch (e) {
      emit(
        state.copyWith(
          status: LoginStatus.pendingDeletion,
          pendingDeletionPurgeAt: e.purgeAt,
          pendingDeletionProvider: 'custom',
        ),
      );
    } on ApiException catch (e) {
      emit(
        state.copyWith(status: LoginStatus.failure, errorMessage: e.message),
      );
    }
  }

  Future<void> loginWithSocial(SocialProvider provider) async {
    emit(state.copyWith(status: LoginStatus.loading));

    try {
      final result = await _socialAuthService.getAuthCode(provider);
      final user = await _repository.socialLogin(
        provider: provider.name,
        code: result.authCode,
        idToken: result.idToken,
        name: result.name,
      );
      _authCubit.onAuthenticated(user);
      emit(state.copyWith(status: LoginStatus.success));
    } on SocialAuthCanceledException {
      emit(state.copyWith(status: LoginStatus.initial));
    } on AccountPendingDeletionException catch (e) {
      emit(
        state.copyWith(
          status: LoginStatus.pendingDeletion,
          pendingDeletionPurgeAt: e.purgeAt,
          pendingDeletionProvider: provider.name,
        ),
      );
    } on ApiException catch (e) {
      emit(
        state.copyWith(status: LoginStatus.failure, errorMessage: e.message),
      );
    } catch (e, stackTrace) {
      AppLogger.error('${provider.name} sign-in failed', e, stackTrace);
      emit(
        state.copyWith(
          status: LoginStatus.failure,
          errorMessage: 'Sign-in failed. Please try again.',
        ),
      );
    }
  }

  String? _validate() {
    if (state.email.trim().isEmpty) return 'Email is required.';
    if (!Validators.isValidEmail(state.email.trim())) {
      return 'Enter a valid email address.';
    }
    if (state.password.isEmpty) return 'Password is required.';
    return null;
  }
}
