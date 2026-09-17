import 'dart:async';

import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:raydar_mobile/core/analytics/analytics_service.dart';
import 'package:raydar_mobile/core/routing/analytics_route_observer.dart';
import 'package:raydar_mobile/core/storage/storage.dart';

import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';
import 'package:raydar_mobile/features/auth/screens/login_screen.dart';
import 'package:raydar_mobile/features/auth/screens/email_verification_screen.dart';
import 'package:raydar_mobile/features/auth/screens/forgot_password_screen.dart';
import 'package:raydar_mobile/features/auth/screens/reset_password_screen.dart';
import 'package:raydar_mobile/features/auth/screens/signup_screen.dart';
import 'package:raydar_mobile/features/budget/budget_screen.dart';
import 'package:raydar_mobile/features/dashboard/dashboard_screen.dart';
import 'package:raydar_mobile/features/onboarding/screens/email_connect_screen.dart';
import 'package:raydar_mobile/features/onboarding/screens/onboarding_preferences_screen.dart';
import 'package:raydar_mobile/features/onboarding/screens/onboarding_senders_screen.dart';
import 'package:raydar_mobile/features/onboarding/screens/welcome_sync_screen.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/features/senders/screens/discover_senders_screen.dart';
import 'package:raydar_mobile/features/senders/screens/manage_senders_screen.dart';
import 'package:raydar_mobile/features/senders/screens/my_submissions_screen.dart';
import 'package:raydar_mobile/features/senders/screens/submit_bank_screen.dart';
import 'package:raydar_mobile/features/lock/lock.dart';
import 'package:raydar_mobile/features/splash/splash.dart';
import 'package:raydar_mobile/features/settings/screens/account_profile_screen.dart';
import 'package:raydar_mobile/features/settings/screens/connected_accounts_screen.dart';
import 'package:raydar_mobile/features/settings/screens/delete_account_screen.dart';
import 'package:raydar_mobile/features/settings/screens/pending_deletion_screen.dart';
import 'package:raydar_mobile/features/settings/screens/currency_display_screen.dart';
import 'package:raydar_mobile/features/settings/screens/notification_settings_screen.dart';
import 'package:raydar_mobile/features/settings/settings_screen.dart';
import 'package:raydar_mobile/features/transaction_review/transaction_review_screen.dart';
import 'package:raydar_mobile/features/transactions/screens/log_spend_screen.dart';
import 'package:raydar_mobile/features/transactions/transaction_list_screen.dart';
import 'package:raydar_mobile/features/transactions/transaction_detail_screen.dart';
import 'package:raydar_mobile/features/welcome/screens/welcome_screen.dart';

import 'routes.dart';

final _rootNavigatorKey = GlobalKey<NavigatorState>();

GoRouter buildRouter(
  AuthCubit authCubit,
  LockCubit lockCubit,
  AnalyticsService analytics,
  SharedPreferences prefs,
) {
  // Paths that should resume the app at the current screen rather than
  // navigate anywhere. Add new callback routes here — no other changes needed.
  const resumePaths = {Routes.oauthSuccess};

  return GoRouter(
    navigatorKey: _rootNavigatorKey,
    initialLocation: Routes.splash,
    observers: [AnalyticsRouteObserver(analytics: analytics)],
    refreshListenable: _RouterRefreshListenable([
      authCubit.stream,
      lockCubit.stream,
    ]),
    onEnter: (context, current, next, router) async {
      // Block resume-only paths only when there is already a screen to return
      // to. On cold start current.uri.path is empty — allow through so the
      // oauthSuccess builder can redirect to the right screen.
      if (resumePaths.contains(next.uri.path) && current.uri.path.isNotEmpty) {
        return const Block.stop();
      }
      return const Allow();
    },
    redirect: (context, state) {
      final authState = authCubit.state;
      final authStatus = authState.status;
      final lockState = lockCubit.state;
      final location = state.matchedLocation;

      // Splash owns its own exit (waits on min hold + auth resolution).
      if (location == Routes.splash) return null;

      final isOnAuthRoute =
          location == Routes.login ||
          location == Routes.signup ||
          location == Routes.emailVerification ||
          location == Routes.forgotPassword ||
          location == Routes.resetPassword ||
          location == Routes.pendingDeletion ||
          location == Routes.welcome;

      const onboardingRoutes = [
        Routes.onboardingSenders,
        Routes.onboardingEmail,
        Routes.onboardingPreferences,
        Routes.onboardingSync,
        Routes.oauthSuccess,
      ];

      final isOnOnboarding = onboardingRoutes.contains(location);

      if (authStatus == AuthStatus.unauthenticated) {
        final hasSeenWelcome =
            prefs.getBool(StorageKeys.hasSeenWelcome) ?? false;

        // Unauthenticated users can only access auth routes (or the welcome
        // carousel, which is one of them).
        if (!isOnAuthRoute) {
          return hasSeenWelcome ? Routes.login : Routes.welcome;
        }
        // Swap welcome <-> login as the entry screen. `hasSeenWelcome` is
        // set both by exiting the carousel and by ever authenticating, so
        // an existing user logging out lands on login, not the carousel.
        if (location == Routes.login && !hasSeenWelcome) {
          return Routes.welcome;
        }
        if (location == Routes.welcome && hasSeenWelcome) {
          return Routes.login;
        }
      }

      if (authStatus == AuthStatus.authenticated) {
        // Authenticated users leave auth routes.
        if (isOnAuthRoute) {
          return authState.user?.onboardingComplete == false
              ? Routes.onboardingEmail
              : Routes.home;
        }

        // Onboarding gate: redirect to onboarding if not complete.
        if (authState.user?.onboardingComplete == false && !isOnOnboarding) {
          return Routes.onboardingEmail;
        }

        final onboarded = authState.user?.onboardingComplete == true;

        // Only first-time PIN setup is routed; unlock is handled by the AppLock overlay.
        if (onboarded && lockState.isReady && !lockState.hasPin) {
          if (location != Routes.pinSetup) return Routes.pinSetup;
        }
      }

      return null;
    },
    routes: [
      GoRoute(
        path: Routes.splash,
        name: Routes.splash,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const SplashScreen(),
      ),
      GoRoute(
        path: Routes.pinSetup,
        name: Routes.pinSetup,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const PinSetupScreen(),
      ),
      StatefulShellRoute.indexedStack(
        builder: (context, state, navigationShell) =>
            BottomNavBar(navigationShell: navigationShell),
        branches: [
          StatefulShellBranch(
            observers: [AnalyticsRouteObserver(analytics: analytics)],
            routes: [
              GoRoute(
                path: Routes.home,
                name: Routes.home,
                builder: (context, state) => const DashboardScreen(),
                routes: [
                  GoRoute(
                    path: Routes.logSpend,
                    parentNavigatorKey: _rootNavigatorKey,
                    builder: (context, state) => const LogSpendScreen(),
                  ),
                ],
              ),
            ],
          ),
          StatefulShellBranch(
            observers: [AnalyticsRouteObserver(analytics: analytics)],
            routes: [
              GoRoute(
                path: Routes.budget,
                name: Routes.budget,
                builder: (context, state) => const BudgetScreen(),
              ),
            ],
          ),
          StatefulShellBranch(
            observers: [AnalyticsRouteObserver(analytics: analytics)],
            routes: [
              GoRoute(
                path: Routes.settings,
                name: Routes.settings,
                builder: (context, state) => const SettingsScreen(),
                routes: [
                  // ── Senders ──────────────────────────────────────────
                  GoRoute(
                    path: Routes.manageSenders,
                    parentNavigatorKey: _rootNavigatorKey,
                    builder: (context, state) => const ManageSendersScreen(),
                    routes: [
                      GoRoute(
                        path: Routes.discoverSenders,
                        parentNavigatorKey: _rootNavigatorKey,
                        builder: (context, state) =>
                            const DiscoverSendersScreen(),
                      ),
                    ],
                  ),
                  GoRoute(
                    path: Routes.submitBank,
                    parentNavigatorKey: _rootNavigatorKey,
                    builder: (context, state) => SubmitBankScreen(
                      resume: state.extra as TemplateSubmission?,
                    ),
                  ),
                  GoRoute(
                    path: Routes.mySubmissions,
                    parentNavigatorKey: _rootNavigatorKey,
                    builder: (context, state) => const MySubmissionsScreen(),
                  ),

                  // ── Account ──────────────────────────────────────────
                  GoRoute(
                    path: Routes.connectedAccounts,
                    parentNavigatorKey: _rootNavigatorKey,
                    builder: (context, state) =>
                        const ConnectedAccountsScreen(),
                  ),
                  GoRoute(
                    path: Routes.accountProfile,
                    parentNavigatorKey: _rootNavigatorKey,
                    builder: (context, state) => const AccountProfileScreen(),
                    routes: [
                      GoRoute(
                        path: Routes.deleteAccount,
                        parentNavigatorKey: _rootNavigatorKey,
                        builder: (context, state) =>
                            const DeleteAccountScreen(),
                      ),
                    ],
                  ),

                  // ── Preferences ──────────────────────────────────────
                  GoRoute(
                    path: Routes.notificationSettings,
                    parentNavigatorKey: _rootNavigatorKey,
                    builder: (context, state) =>
                        const NotificationSettingsScreen(),
                  ),
                  GoRoute(
                    path: Routes.currencyDisplaySettings,
                    parentNavigatorKey: _rootNavigatorKey,
                    builder: (context, state) => const CurrencyDisplayScreen(),
                  ),

                  // ── Security ─────────────────────────────────────────
                  GoRoute(
                    path: Routes.changePin,
                    parentNavigatorKey: _rootNavigatorKey,
                    builder: (context, state) => const ChangePinScreen(),
                  ),
                ],
              ),
            ],
          ),
        ],
      ),
      GoRoute(
        path: Routes.transactions,
        name: Routes.transactions,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const TransactionListScreen(),
      ),
      GoRoute(
        path: Routes.transactionDetail,
        name: Routes.transactionDetail,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) {
          final id = state.pathParameters['id']!;
          return TransactionDetailScreen(transactionId: id);
        },
      ),
      GoRoute(
        path: Routes.transactionReview,
        name: Routes.transactionReview,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const TransactionReviewScreen(),
      ),
      GoRoute(
        path: Routes.oauthSuccess,
        name: Routes.oauthSuccess,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) {
          // Active-session deep links are blocked by onEnter, so this route
          // only fires on cold start (app launched directly from the link).
          // Navigate to connected accounts so the user sees the result.
          WidgetsBinding.instance.addPostFrameCallback((_) {
            if (!context.mounted) return;
            if (context.canPop()) {
              context.pop();
            } else {
              context.go(SettingsRoutes.connectedAccounts);
            }
          });
          return const Scaffold(
            body: Center(child: CircularProgressIndicator()),
          );
        },
      ),
      GoRoute(
        path: Routes.pendingDeletion,
        name: Routes.pendingDeletion,
        parentNavigatorKey: _rootNavigatorKey,
        redirect: (_, state) => state.extra == null ? Routes.login : null,
        builder: (context, state) {
          final extra =
              state.extra!
                  as ({DateTime purgeAt, String provider, String email});
          return PendingDeletionScreen(
            purgeAt: extra.purgeAt,
            provider: extra.provider,
            email: extra.email,
          );
        },
      ),
      GoRoute(
        path: Routes.onboardingSenders,
        name: Routes.onboardingSenders,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const OnboardingSendersScreen(),
      ),
      GoRoute(
        path: Routes.onboardingEmail,
        name: Routes.onboardingEmail,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const EmailConnectScreen(),
      ),
      GoRoute(
        path: Routes.onboardingPreferences,
        name: Routes.onboardingPreferences,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const OnboardingPreferencesScreen(),
      ),
      GoRoute(
        path: Routes.onboardingSync,
        name: Routes.onboardingSync,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const WelcomeSyncScreen(),
      ),
      GoRoute(
        path: Routes.welcome,
        name: Routes.welcome,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const WelcomeScreen(),
      ),
      GoRoute(
        path: Routes.signup,
        name: Routes.signup,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const SignupScreen(),
      ),
      GoRoute(
        path: Routes.login,
        name: Routes.login,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const LoginScreen(),
      ),
      GoRoute(
        path: Routes.emailVerification,
        name: Routes.emailVerification,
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
        name: Routes.forgotPassword,
        parentNavigatorKey: _rootNavigatorKey,
        builder: (context, state) => const ForgotPasswordScreen(),
      ),
      GoRoute(
        path: Routes.resetPassword,
        name: Routes.resetPassword,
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

class _RouterRefreshListenable extends ChangeNotifier {
  _RouterRefreshListenable(List<Stream<Object?>> streams) {
    _subscriptions = streams
        .map((stream) => stream.listen((_) => notifyListeners()))
        .toList(growable: false);
  }

  late final List<StreamSubscription<Object?>> _subscriptions;

  @override
  void dispose() {
    for (final sub in _subscriptions) {
      sub.cancel();
    }
    super.dispose();
  }
}
