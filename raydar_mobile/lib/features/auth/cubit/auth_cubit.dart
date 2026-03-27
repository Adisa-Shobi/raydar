import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';

class AuthCubit extends Cubit<AuthState> {
  AuthCubit({required AuthRepository repository})
    : _repository = repository,
      super(const AuthState());

  final AuthRepository _repository;

  Future<void> checkAuthStatus() async {
    final hasSession = await _repository.hasExistingSession();
    if (hasSession) {
      final user = await _repository.getStoredUser();
      emit(AuthState(status: AuthStatus.authenticated, user: user));
    } else {
      emit(const AuthState(status: AuthStatus.unauthenticated));
    }
  }

  void onAuthenticated(User user) {
    emit(AuthState(status: AuthStatus.authenticated, user: user));
  }

  void onUnauthenticated() {
    emit(const AuthState(status: AuthStatus.unauthenticated));
  }

  Future<void> markOnboardingComplete() async {
    await _repository.setOnboardingComplete();
    if (state.user != null) {
      emit(
        state.copyWith(user: state.user!.copyWith(onboardingComplete: true)),
      );
    }
  }

  Future<void> logout() async {
    emit(state.copyWith(status: AuthStatus.loggingOut));
    await _repository.logout();
    emit(const AuthState(status: AuthStatus.unauthenticated));
  }
}
