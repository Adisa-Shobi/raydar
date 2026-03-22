import 'dart:async';

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';
import 'package:raydar_mobile/features/auth/screens/login_screen.dart';
import 'package:raydar_mobile/features/auth/screens/signup_screen.dart';
import 'package:raydar_mobile/features/home/home_screen.dart';
import 'package:raydar_mobile/features/settings/settings_screen.dart';

import 'routes.dart';

final _rootNavigatorKey = GlobalKey<NavigatorState>();

GoRouter buildRouter(AuthCubit authCubit) {
  return GoRouter(
    navigatorKey: _rootNavigatorKey,
    initialLocation: Routes.home,
    refreshListenable: _AuthRefreshListenable(authCubit.stream),
    redirect: (context, state) {
      final authStatus = authCubit.state.status;
      final isOnAuthRoute =
          state.matchedLocation == Routes.login ||
          state.matchedLocation == Routes.signup;

      if (authStatus == AuthStatus.unauthenticated && !isOnAuthRoute) {
        return Routes.login;
      }

      if (authStatus == AuthStatus.authenticated && isOnAuthRoute) {
        return Routes.home;
      }

      return null;
    },
    routes: [
      GoRoute(
        path: Routes.home,
        builder: (context, state) => const HomeScreen(),
      ),
      GoRoute(
        path: Routes.settings,
        builder: (context, state) => const SettingsScreen(),
      ),
      GoRoute(
        path: Routes.signup,
        builder: (context, state) => const SignupScreen(),
      ),
      GoRoute(
        path: Routes.login,
        builder: (context, state) => const LoginScreen(),
      ),
    ],
  );
}

class _AuthRefreshListenable extends ChangeNotifier {
  _AuthRefreshListenable(Stream<AuthState> stream) {
    _subscription = stream.listen((_) => notifyListeners());
  }

  late final StreamSubscription<AuthState> _subscription;

  @override
  void dispose() {
    _subscription.cancel();
    super.dispose();
  }
}
