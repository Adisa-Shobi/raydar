import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:google_sign_in/google_sign_in.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/signup_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/models/password_strength.dart';

class SignupCubit extends Cubit<SignupState> {
  SignupCubit({
    required AuthRepository repository,
    required AuthCubit authCubit,
    required GoogleSignIn googleSignIn,
  }) : _repository = repository,
       _authCubit = authCubit,
       _googleSignIn = googleSignIn,
       super(const SignupState());

  final AuthRepository _repository;
  final AuthCubit _authCubit;
  final GoogleSignIn _googleSignIn;

  void emailChanged(String value) {
    emit(state.copyWith(email: value, status: SignupStatus.initial));
  }

  void passwordChanged(String value) {
    emit(
      state.copyWith(
        password: value,
        passwordStrength: _calculateStrength(value),
        status: SignupStatus.initial,
      ),
    );
  }

  void confirmPasswordChanged(String value) {
    emit(state.copyWith(confirmPassword: value, status: SignupStatus.initial));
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
        email: state.email.trim(),
        password: state.password,
      );
      emit(state.copyWith(status: SignupStatus.success));
    } on ApiException catch (e) {
      emit(
        state.copyWith(status: SignupStatus.failure, errorMessage: e.message),
      );
    }
  }

  Future<void> signupWithGoogle() async {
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
      final googleUser = await _googleSignIn.signIn();
      if (googleUser == null) {
        emit(state.copyWith(status: SignupStatus.initial));
        return;
      }

      final authCode = googleUser.serverAuthCode;
      if (authCode == null) {
        emit(
          state.copyWith(
            status: SignupStatus.failure,
            errorMessage: 'Could not authenticate with Google.',
          ),
        );
        return;
      }

      final user = await _repository.socialLogin(
        provider: 'google',
        code: authCode,
      );
      _authCubit.onAuthenticated(user);
      emit(state.copyWith(status: SignupStatus.success));
    } on ApiException catch (e) {
      emit(
        state.copyWith(status: SignupStatus.failure, errorMessage: e.message),
      );
    } catch (e, stackTrace) {
      AppLogger.error('Google sign-in failed', e, stackTrace);
      emit(
        state.copyWith(
          status: SignupStatus.failure,
          errorMessage: 'Google sign-in failed. Please try again.',
        ),
      );
    }
  }

  String? _validate() {
    if (state.email.trim().isEmpty) return 'Email is required.';
    if (!_isValidEmail(state.email.trim())) {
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

  bool _isValidEmail(String email) {
    return RegExp(r'^[^@\s]+@[^@\s]+\.[^@\s]+$').hasMatch(email);
  }

  PasswordStrength _calculateStrength(String password) {
    if (password.isEmpty) return PasswordStrength.none;
    if (password.length < 8) return PasswordStrength.weak;

    int score = 0;
    if (password.length >= 12) score++;
    if (RegExp(r'[A-Z]').hasMatch(password)) score++;
    if (RegExp(r'[0-9]').hasMatch(password)) score++;
    if (RegExp(r'[!@#\$%^&*(),.?":{}|<>]').hasMatch(password)) score++;

    if (score <= 1) return PasswordStrength.weak;
    if (score <= 2) return PasswordStrength.medium;
    return PasswordStrength.strong;
  }
}
