import 'dart:async';

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';
import 'package:raydar_mobile/features/auth/screens/login_screen.dart';
import 'package:raydar_mobile/features/auth/screens/email_verification_screen.dart';
import 'package:raydar_mobile/features/auth/screens/forgot_password_screen.dart';
import 'package:raydar_mobile/features/auth/screens/reset_password_screen.dart';
import 'package:raydar_mobile/features/auth/screens/signup_screen.dart';
import 'package:raydar_mobile/features/dashboard/dashboard_screen.dart';
import 'package:raydar_mobile/features/onboarding/screens/email_connect_screen.dart';
import 'package:raydar_mobile/features/onboarding/screens/onboarding_preferences_screen.dart';
import 'package:raydar_mobile/features/onboarding/screens/onboarding_senders_screen.dart';
import 'package:raydar_mobile/features/onboarding/screens/welcome_sync_screen.dart';
import 'package:raydar_mobile/features/senders/screens/add_sender_screen.dart';
import 'package:raydar_mobile/features/senders/screens/manage_senders_screen.dart';
import 'package:raydar_mobile/features/senders/screens/template_library_screen.dart';
import 'package:raydar_mobile/features/settings/screens/currency_display_screen.dart';
import 'package:raydar_mobile/features/settings/screens/notification_settings_screen.dart';
import 'package:raydar_mobile/features/settings/settings_screen.dart';
import 'package:raydar_mobile/features/review_queue/review_queue_screen.dart';
import 'package:raydar_mobile/features/transactions/transaction_list_screen.dart';
import 'package:raydar_mobile/features/transactions/transaction_detail_screen.dart';

import 'routes.dart';

final _rootNavigatorKey = GlobalKey<NavigatorState>();

GoRouter buildRouter(AuthCubit authCubit) {
  return GoRouter(
    navigatorKey: _rootNavigatorKey,
    initialLocation: Routes.home,
    refreshListenable: _AuthRefreshListenable(authCubit.stream),
    redirect: (context, state) {
      final authState = authCubit.state;
      final authStatus = authState.status;
      final location = state.matchedLocation;

      final isOnAuthRoute =
          location == Routes.login ||
          location == Routes.signup ||
          location == Routes.emailVerification ||
          location == Routes.forgotPassword ||
          location == Routes.resetPassword;

      const onboardingRoutes = [
        Routes.onboarding,
        Routes.onboardingSenders,
        Routes.onboardingPreferences,
        Routes.onboardingSync,
      ];

      final isOnOnboarding = onboardingRoutes.contains(location);

      // Unauthenticated users can only access auth routes.
      if (authStatus == AuthStatus.unauthenticated && !isOnAuthRoute) {
        return Routes.login;
      }

      if (authStatus == AuthStatus.authenticated) {
        // Authenticated users leave auth routes.
        if (isOnAuthRoute) {
          return authState.user?.onboardingComplete == false
              ? Routes.onboarding
              : Routes.home;
        }

        // Onboarding gate: redirect to onboarding if not complete.
        if (authState.user?.onboardingComplete == false && !isOnOnboarding) {
          return Routes.onboarding;
        }
      }

      return null;
    },
    routes: [
      GoRoute(
        path: Routes.home,
        builder: (context, state) => const DashboardScreen(),
      ),
      GoRoute(
        path: Routes.transactions,
        builder: (context, state) => const TransactionListScreen(),
      ),
      GoRoute(
        path: Routes.transactionDetail,
        builder: (context, state) {
          final id = state.pathParameters['id']!;
          return TransactionDetailScreen(transactionId: id);
        },
      ),
      GoRoute(
        path: Routes.reviewQueue,
        builder: (context, state) => const ReviewQueueScreen(),
      ),
      GoRoute(
        path: Routes.settings,
        builder: (context, state) => const SettingsScreen(),
      ),
      GoRoute(
        path: Routes.notificationSettings,
        builder: (context, state) => const NotificationSettingsScreen(),
      ),
      GoRoute(
        path: Routes.currencyDisplaySettings,
        builder: (context, state) => const CurrencyDisplayScreen(),
      ),
      GoRoute(
        path: Routes.onboarding,
        builder: (context, state) => const EmailConnectScreen(),
      ),
      GoRoute(
        path: Routes.onboardingSenders,
        builder: (context, state) => const OnboardingSendersScreen(),
      ),
      GoRoute(
        path: Routes.onboardingPreferences,
        builder: (context, state) => const OnboardingPreferencesScreen(),
      ),
      GoRoute(
        path: Routes.onboardingSync,
        builder: (context, state) => const WelcomeSyncScreen(),
      ),
      GoRoute(
        path: Routes.manageSenders,
        builder: (context, state) => const ManageSendersScreen(),
      ),
      GoRoute(
        path: Routes.addSender,
        builder: (context, state) => const AddSenderScreen(),
      ),
      GoRoute(
        path: Routes.templateLibrary,
        builder: (context, state) => const TemplateLibraryScreen(),
      ),
      GoRoute(
        path: Routes.signup,
        builder: (context, state) => const SignupScreen(),
      ),
      GoRoute(
        path: Routes.login,
        builder: (context, state) => const LoginScreen(),
      ),
      GoRoute(
        path: Routes.emailVerification,
        builder: (context, state) {
          final email = state.extra as String?;
          if (email == null) {
            return const SignupScreen();
          }
          return EmailVerificationScreen(email: email);
        },
      ),
      GoRoute(
        path: Routes.forgotPassword,
        builder: (context, state) => const ForgotPasswordScreen(),
      ),
      GoRoute(
        path: Routes.resetPassword,
        builder: (context, state) {
          final token = state.extra as String?;
          if (token == null) {
            return const LoginScreen();
          }
          return ResetPasswordScreen(resetToken: token);
        },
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
