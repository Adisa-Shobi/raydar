import 'dart:async';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/notifications/notifications.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';

class AuthCubit extends Cubit<AuthState> {
  AuthCubit({
    required AuthRepository repository,
    required NotificationService notifications,
  }) : _repository = repository,
       _notifications = notifications,
       super(const AuthState());

  final AuthRepository _repository;
  final NotificationService _notifications;

  Future<void> checkAuthStatus() async {
    final hasSession = await _repository.hasExistingSession();
    if (hasSession) {
      final user = await _repository.getStoredUser();
      emit(AuthState(status: AuthStatus.authenticated, user: user));
      if (user != null) {
        unawaited(_notifications.attachTo(user.notificationTopic));
      }
    } else {
      emit(const AuthState(status: AuthStatus.unauthenticated));
    }
  }

  void onAuthenticated(User user) {
    emit(AuthState(status: AuthStatus.authenticated, user: user));
    _notifications.attachTo(user.notificationTopic);
  }

  void onUnauthenticated() {
    emit(const AuthState(status: AuthStatus.unauthenticated));
    _notifications.detach();
  }

  Future<void> markOnboardingComplete() async {
    await _repository.setOnboardingComplete();
    final user = state.user;
    if (user != null) {
      emit(state.copyWith(user: user.copyWith(onboardingComplete: true)));
    }
  }

  Future<void> logout() async {
    emit(state.copyWith(status: AuthStatus.loggingOut));
    await _repository.logout();
    emit(const AuthState(status: AuthStatus.unauthenticated));
    unawaited(_notifications.detach());
  }
}
