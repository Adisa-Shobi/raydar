import 'dart:async';

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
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
import 'package:raydar_mobile/features/splash/splash.dart';
import 'package:raydar_mobile/features/settings/screens/account_profile_screen.dart';
import 'package:raydar_mobile/features/settings/screens/connected_accounts_screen.dart';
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
    initialLocation: Routes.splash,
    refreshListenable: _AuthRefreshListenable(authCubit.stream),
    redirect: (context, state) {
      final authState = authCubit.state;
      final authStatus = authState.status;
      final location = state.matchedLocation;

      // Splash owns its own exit (waits on min hold + auth resolution).
      if (location == Routes.splash) return null;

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
        path: Routes.splash,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const SplashScreen(),
      ),
      StatefulShellRoute.indexedStack(
        builder: (context, state, navigationShell) =>
            BottomNavBar(navigationShell: navigationShell),
        branches: [
          StatefulShellBranch(
            routes: [
              GoRoute(
                path: Routes.home,
                builder: (context, state) => const DashboardScreen(),
              ),
            ],
          ),
          StatefulShellBranch(
            routes: [
              GoRoute(
                path: Routes.settings,
                builder: (context, state) => const SettingsScreen(),
              ),
            ],
          ),
        ],
      ),
      GoRoute(
        path: Routes.transactions,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const TransactionListScreen(),
      ),
      GoRoute(
        path: Routes.transactionDetail,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) {
          final id = state.pathParameters['id']!;
          return TransactionDetailScreen(transactionId: id);
        },
      ),
      GoRoute(
        path: Routes.reviewQueue,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const ReviewQueueScreen(),
      ),
      GoRoute(
        path: Routes.notificationSettings,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const NotificationSettingsScreen(),
      ),
      GoRoute(
        path: Routes.currencyDisplaySettings,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const CurrencyDisplayScreen(),
      ),
      GoRoute(
        path: Routes.accountProfile,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const AccountProfileScreen(),
      ),
      GoRoute(
        path: Routes.connectedAccounts,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const ConnectedAccountsScreen(),
      ),
      GoRoute(
        path: Routes.onboarding,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const EmailConnectScreen(),
      ),
      GoRoute(
        path: Routes.onboardingSenders,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const OnboardingSendersScreen(),
      ),
      GoRoute(
        path: Routes.onboardingPreferences,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const OnboardingPreferencesScreen(),
      ),
      GoRoute(
        path: Routes.onboardingSync,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const WelcomeSyncScreen(),
      ),
      GoRoute(
        path: Routes.manageSenders,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const ManageSendersScreen(),
      ),
      GoRoute(
        path: Routes.addSender,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const AddSenderScreen(),
      ),
      GoRoute(
        path: Routes.templateLibrary,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const TemplateLibraryScreen(),
      ),
      GoRoute(
        path: Routes.signup,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const SignupScreen(),
      ),
      GoRoute(
        path: Routes.login,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const LoginScreen(),
      ),
      GoRoute(
        path: Routes.emailVerification,
        parentNavigatorKey: _rootNavigatorKey,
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
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const ForgotPasswordScreen(),
      ),
      GoRoute(
        path: Routes.resetPassword,
        parentNavigatorKey: _rootNavigatorKey,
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
