import 'dart:async';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/analytics/analytics_service.dart';
import 'package:raydar_mobile/core/analytics/analytics_events.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/core/utils/validators.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/signup_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/data/social_auth_service.dart';
import 'package:raydar_mobile/features/auth/models/password_strength.dart';

class SignupCubit extends Cubit<SignupState> {
  SignupCubit({
    required AuthRepository repository,
    required AuthCubit authCubit,
    required SocialAuthService socialAuthService,
  }) : _repository = repository,
       _authCubit = authCubit,
       _socialAuthService = socialAuthService,
       super(const SignupState());

  final AuthRepository _repository;
  final AuthCubit _authCubit;
  final SocialAuthService _socialAuthService;

  void nameChanged(String value) {
    emit(
      state.copyWith(
        name: value,
        status: SignupStatus.initial,
        errorMessage: null,
      ),
    );
  }

  void nextStep() {
    if (state.isProfileValid) {
      emit(state.copyWith(currentStep: SignupStep.credentials));
    }
  }

  void previousStep() {
    emit(state.copyWith(currentStep: SignupStep.profile));
  }

  void emailChanged(String value) {
    emit(
      state.copyWith(
        email: value,
        status: SignupStatus.initial,
        errorMessage: null,
      ),
    );
  }

  void passwordChanged(String value) {
    emit(
      state.copyWith(
        password: value,
        passwordStrength: PasswordStrength.calculate(value),
        status: SignupStatus.initial,
        errorMessage: null,
      ),
    );
  }

  void confirmPasswordChanged(String value) {
    emit(
      state.copyWith(
        confirmPassword: value,
        status: SignupStatus.initial,
        errorMessage: null,
      ),
    );
  }

  void toggleTerms(bool value) {
    emit(state.copyWith(agreedToTerms: value));
  }

  void togglePasswordVisibility() {
    emit(state.copyWith(obscurePassword: !state.obscurePassword));
  }

  void toggleConfirmPasswordVisibility() {
    emit(state.copyWith(obscureConfirmPassword: !state.obscureConfirmPassword));
  }

  Future<void> signup() async {
    final error = _validate();
    if (error != null) {
      emit(state.copyWith(status: SignupStatus.failure, errorMessage: error));
      return;
    }

    emit(state.copyWith(status: SignupStatus.loading));

    try {
      await _repository.signup(
        name: state.name.trim(),
        email: state.email.trim(),
        password: state.password,
      );
      unawaited(
        sl<AnalyticsService>().track(AnalyticsEvents.signupCompleted, {
          AnalyticsParams.method: 'Email',
        }),
      );
      emit(state.copyWith(status: SignupStatus.success));
    } on ApiException catch (e) {
      emit(
        state.copyWith(status: SignupStatus.failure, errorMessage: e.message),
      );
    }
  }

  Future<void> signupWithSocial(SocialProvider provider) async {
    if (!state.agreedToTerms) {
      emit(
        state.copyWith(
          status: SignupStatus.failure,
          errorMessage: 'Kindly agree to Terms and Services.',
        ),
      );
      return;
    }

    emit(state.copyWith(status: SignupStatus.loading));

    try {
      final result = await _socialAuthService.getAuthCode(provider);
      final user = await _repository.socialLogin(
        provider: provider.name,
        code: result.authCode,
        idToken: result.idToken,
        name: result.name,
      );
      _authCubit.onAuthenticated(user);
      unawaited(
        sl<AnalyticsService>().track(AnalyticsEvents.signupCompleted, {
          AnalyticsParams.method: provider.name,
        }),
      );
      emit(state.copyWith(status: SignupStatus.success));
    } on SocialAuthCanceledException {
      emit(state.copyWith(status: SignupStatus.initial));
    } on AccountPendingDeletionException catch (e) {
      emit(
        state.copyWith(
          status: SignupStatus.pendingDeletion,
          pendingDeletionPurgeAt: e.purgeAt,
          pendingDeletionProvider: provider.name,
        ),
      );
    } on ApiException catch (e) {
      emit(
        state.copyWith(status: SignupStatus.failure, errorMessage: e.message),
      );
    } catch (e, stackTrace) {
      _handleUnknownError(e, stackTrace, provider.name);
    }
  }

  void _handleUnknownError(
    Object error,
    StackTrace stackTrace,
    String context,
  ) {
    AppLogger.error('$context sign-up failed', error, stackTrace);
    emit(
      state.copyWith(
        status: SignupStatus.failure,
        errorMessage: 'Sign-up failed. Please try again.',
      ),
    );
  }

  String? _validate() {
    if (state.name.trim().isEmpty) return 'Name is required.';
    if (state.email.trim().isEmpty) return 'Email is required.';
    if (!Validators.isValidEmail(state.email.trim())) {
      return 'Enter a valid email address.';
    }
    if (state.password.isEmpty) return 'Password is required.';
    if (state.password.length < 8) {
      return 'Password must be at least 8 characters.';
    }
    if (state.password != state.confirmPassword) {
      return 'Passwords do not match.';
    }
    if (!state.agreedToTerms) {
      return 'You must agree to the Terms of Service.';
    }
    return null;
  }
}
