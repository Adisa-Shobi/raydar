import 'dart:async';
import 'dart:io';

import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:get_it/get_it.dart';
import 'package:go_router/go_router.dart';
import 'package:google_sign_in/google_sign_in.dart';
import 'package:raydar_mobile/core/config/config.dart';
import 'package:raydar_mobile/core/analytics/activation_tracker.dart';
import 'package:raydar_mobile/core/analytics/analytics_service.dart';
import 'package:raydar_mobile/core/analytics/firebase_analytics_service.dart';
import 'package:raydar_mobile/core/analytics/analytics_events.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/conversion/conversion.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/native/native_config.dart';
import 'package:raydar_mobile/core/native/pending_spend_drain_service.dart';
import 'package:raydar_mobile/core/notifications/notifications.dart';
import 'package:raydar_mobile/core/routing/app_router.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/storage/storage.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/data/social_auth_service.dart';
import 'package:raydar_mobile/features/budget/data/budget_repository.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/senders/data/discovery_cache_store.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/features/senders/data/template_submission_repository.dart';
import 'package:raydar_mobile/features/dashboard/data/dashboard_repository.dart';
import 'package:raydar_mobile/features/lock/lock.dart';
import 'package:raydar_mobile/features/settings/data/account_repository.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';
import 'package:raydar_mobile/features/transaction_review/data/transaction_review_repository.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';

import 'package:shared_preferences/shared_preferences.dart';

final sl = GetIt.instance;

Future<void> setupDependencies() async {
  await Firebase.initializeApp();
  FirebaseMessaging.onBackgroundMessage(firebaseMessagingBackgroundHandler);

  // Storage
  sl.registerLazySingleton<SecureStorageService>(() => SecureStorageService());

  // Network
  sl.registerLazySingleton<DioClient>(() => DioClient());

  // Notifications
  sl.registerLazySingleton<NotificationService>(() => NotificationService());

  // Analytics
  sl.registerLazySingleton<AnalyticsService>(() => FirebaseAnalyticsService());

  // Feature flags
  sl.registerLazySingleton<FeatureFlagsService>(
    () => FeatureFlagsService(
      onExperimentExposure: (data) =>
          sl<AnalyticsService>().track(AnalyticsEvents.experimentViewed, {
            AnalyticsParams.experiment: data.experiment.key,
            // ignore: use_null_aware_elements
            if (data.experimentResult.variationID != null)
              AnalyticsParams.variation: data.experimentResult.variationID!,
          }),
    ),
  );

  // Billing
  sl.registerLazySingleton<BillingService>(() => BillingService());
  sl.registerLazySingleton<BillingRepository>(
    () => BillingRepository(dio: sl<DioClient>().dio),
  );
  sl.registerLazySingleton<EntitlementCubit>(
    () => EntitlementCubit(
      repository: sl<BillingRepository>(),
      billing: sl<BillingService>(),
    ),
  );

  // App Event Bus
  sl.registerLazySingleton<AppEventBus>(() => AppEventBus());

  // Conversion event bus
  final prefs = await SharedPreferences.getInstance();
  sl.registerLazySingleton<SharedPreferences>(() => prefs);
  // The iOS Log Spend intent runs outside the engine and reads its API host
  // from NSUserDefaults — publish it before anything can log a spend.
  sl.registerLazySingleton<NativeConfig>(() => NativeConfig(prefs));
  await sl<NativeConfig>().publishBaseUrl();
  sl.registerLazySingleton<ConversionEventBus>(() => ConversionEventBus());
  sl.registerLazySingleton<ConversionPromptStore>(
    () => ConversionPromptStore(sl<SharedPreferences>()),
  );
  sl.registerLazySingleton<NotificationReminderStore>(
    () => NotificationReminderStore(sl<SharedPreferences>()),
  );
  sl.registerLazySingleton<ActivationTracker>(
    () => ActivationTracker(
      prefs: sl<SharedPreferences>(),
      analytics: sl<AnalyticsService>(),
    ),
  );
  sl.registerLazySingleton<ConversionPromptCubit>(
    () => ConversionPromptCubit(store: sl<ConversionPromptStore>()),
  );
  sl.registerLazySingleton<ConversionEngine>(
    () => ConversionEngine(
      bus: sl<ConversionEventBus>(),
      triggers: buildTriggers(),
      entitlement: sl<EntitlementCubit>(),
      featureFlags: sl<FeatureFlagsService>(),
      store: sl<ConversionPromptStore>(),
      promptCubit: sl<ConversionPromptCubit>(),
    ),
  );

  // Google Sign-In
  sl.registerLazySingleton<GoogleSignIn>(
    () => GoogleSignIn(
      clientId: Platform.isIOS && AppConfig.googleIosClientId.isNotEmpty
          ? AppConfig.googleIosClientId
          : null,
      serverClientId: AppConfig.googleServerClientId.isNotEmpty
          ? AppConfig.googleServerClientId
          : null,
      forceCodeForRefreshToken: true,
    ),
  );

  sl.registerLazySingleton<SocialAuthService>(
    () => SocialAuthService(googleSignIn: sl<GoogleSignIn>()),
  );

  // Repositories
  sl.registerLazySingleton<AuthRepository>(
    () => AuthRepository(
      dio: sl<DioClient>().dio,
      storage: sl<SecureStorageService>(),
    ),
  );

  sl.registerLazySingleton<OnboardingRepository>(
    () => OnboardingRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<JobRepository>(
    () => JobRepository(dioClient: sl<DioClient>()),
  );

  // Transient: each cubit polling a job gets its own instance.
  sl.registerFactory<JobPoller>(
    () => JobPoller(repository: sl<JobRepository>()),
  );

  sl.registerLazySingleton<DiscoveryCacheStore>(
    () => DiscoveryCacheStore(sl<SharedPreferences>()),
  );
  sl.registerLazySingleton<SenderRepository>(
    () => SenderRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<TemplateSubmissionRepository>(
    () => TemplateSubmissionRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<SettingsRepository>(
    () => SettingsRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<AccountRepository>(
    () => AccountRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<DashboardRepository>(
    () => DashboardRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<BudgetRepository>(
    () => BudgetRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<TransactionRepository>(
    () => TransactionRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<TransactionReviewRepository>(
    () => TransactionReviewRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<PendingSpendDrainService>(
    () => PendingSpendDrainService(
      repository: sl<TransactionRepository>(),
      appEventBus: sl<AppEventBus>(),
    ),
  );

  // Biometric + Lock
  sl.registerLazySingleton<BiometricService>(() => BiometricService());
  sl.registerLazySingleton<LockRepository>(
    () => LockRepository(
      storage: sl<SecureStorageService>(),
      biometric: sl<BiometricService>(),
    ),
  );

  // App-level cubits
  sl.registerLazySingleton<LockCubit>(
    () => LockCubit(
      repository: sl<LockRepository>(),
      biometric: sl<BiometricService>(),
    ),
  );
  sl.registerLazySingleton<AuthCubit>(
    () => AuthCubit(
      repository: sl<AuthRepository>(),
      notifications: sl<NotificationService>(),
    ),
  );

  // Auth fan-out: keeps feature-flag context + RevenueCat identity in sync with
  // the signed-in user, and clears the lock PIN when the session ends. Feature
  // flags, billing, and lock share this listener so we subscribe to AuthCubit
  // once.
  sl<AuthCubit>().stream.listen((authState) async {
    final ff = sl<FeatureFlagsService>();
    final billing = sl<BillingService>();
    if (authState.status == AuthStatus.authenticated &&
        authState.user != null) {
      final user = authState.user!;
      await ff.updateContext(
        EvalContext(
          userHash: user.userHash,
          platform: Platform.isIOS ? 'ios' : 'android',
        ),
      );
      unawaited(sl<AnalyticsService>().identify(user.id));
      // Anyone who's ever authenticated on this device has seen (or doesn't
      // need) the pre-signin welcome carousel — a later logout goes straight
      // to login, not back through the carousel.
      unawaited(
        sl<SharedPreferences>().setBool(StorageKeys.hasSeenWelcome, true),
      );
      // Billing failure must not break auth handling.
      try {
        await billing.logIn(user.id);
      } catch (err, stack) {
        AppLogger.error('Billing logIn failed', err, stack);
      }
      // Refresh app-wide Plus state for the signed-in user (server truth).
      // Awaited: conversion triggers below read entitlement state synchronously.
      await sl<EntitlementCubit>().refresh();
      // Emit tenure fact if account age is known. The engine is the sole gate.
      if (user.createdAt != null) {
        final days = DateTime.now().difference(user.createdAt!).inDays;
        sl<ConversionEventBus>().emit(AppSessionStarted(accountAgeDays: days));
      }
      return;
    }
    if (authState.status != AuthStatus.unauthenticated) return;
    unawaited(sl<AnalyticsService>().reset());
    await ff.clearContext();
    sl<EntitlementCubit>().clear();
    try {
      await billing.logOut();
    } catch (err, stack) {
      AppLogger.error('Billing logOut failed', err, stack);
    }
    try {
      await sl<LockRepository>().clearPin();
      sl<LockCubit>().onPinCleared();
    } catch (err, stack) {
      AppLogger.error('Auth-lock cleanup failed', err, stack);
    }
    // Clear conversion cooldown history so a new user on the same device
    // starts fresh (SharedPreferences survives SecureStorageService.clearAll).
    try {
      await sl<ConversionPromptStore>().clear();
    } catch (err, stack) {
      AppLogger.error('Conversion store clear failed', err, stack);
    }
    try {
      await sl<NotificationReminderStore>().clear();
    } catch (err, stack) {
      AppLogger.error('Notification reminder store clear failed', err, stack);
    }
    try {
      await sl<DiscoveryCacheStore>().clear();
    } catch (err, stack) {
      AppLogger.error('Discovery cache store clear failed', err, stack);
    }
    // Flush in-memory cubit state — the singleton survives across logins so
    // active banners and queued requests must be cleared to prevent cross-user
    // bleed and banner-on-login-screen artifacts.
    sl<ConversionPromptCubit>().cancelPending();
  });

  // Interceptor wiring (imperative — not a get_it registration)
  sl<DioClient>().addInterceptor(
    AuthInterceptor(
      storage: sl<SecureStorageService>(),
      dio: sl<DioClient>().dio,
      onForceLogout: sl<AuthCubit>().onUnauthenticated,
    ),
  );

  sl.registerLazySingleton<GoRouter>(
    () => buildRouter(
      sl<AuthCubit>(),
      sl<LockCubit>(),
      sl<AnalyticsService>(),
      sl<SharedPreferences>(),
    ),
  );

  // Awaited before the checkAuthStatus kick-off below so the auth listener's
  // logIn never races ahead of configure.
  try {
    await sl<BillingService>().configure();
  } catch (err, stack) {
    AppLogger.error('Failed to configure BillingService', err, stack);
  }

  // Force-create EntitlementCubit so its RevenueCat CustomerInfo listener is
  // registered once, post-configure (before the auth listener can fire logIn).
  sl<EntitlementCubit>();

  // Start the conversion engine once so the broadcast subscription is live
  // before the first auth event fires.
  sl<ConversionEngine>().start();

  // Awaited so the cold-start deep link (post-frame callback inside
  // initialize) fires after checkAuthStatus has set the router state.
  try {
    await sl<NotificationService>().initialize(
      onDeepLink: (path) {
        // Drop a stale /budget deep link when the feature is dark.
        if (path == Routes.budget &&
            !sl<FeatureFlagsService>().isEnabled(Flag.budget)) {
          return;
        }
        sl<GoRouter>().go(path);
      },
    );
  } catch (err, stack) {
    AppLogger.error('Failed to initialize NotificationService', err, stack);
  }

  // Kick off session check non-blocking; the splash screen waits on the
  // AuthCubit to leave its initial `unknown` state before navigating.
  // On error, force unauthenticated so the splash exits to /login instead
  // of hanging until the max-wait timeout.
  unawaited(
    sl<AuthCubit>().checkAuthStatus().catchError((Object error, StackTrace st) {
      AppLogger.error('Initial auth check failed', error, st);
      sl<AuthCubit>().onUnauthenticated();
    }),
  );

  unawaited(
    sl<LockCubit>().load().catchError((Object error, StackTrace st) {
      AppLogger.error('Initial lock state load failed', error, st);
    }),
  );

  unawaited(
    sl<FeatureFlagsService>().initialize().catchError((
      Object error,
      StackTrace st,
    ) {
      AppLogger.error('Feature flags initialize failed', error, st);
    }),
  );
}
