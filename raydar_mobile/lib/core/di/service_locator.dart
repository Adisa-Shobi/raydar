import 'dart:async';
import 'dart:io';

import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:get_it/get_it.dart';
import 'package:go_router/go_router.dart';
import 'package:google_sign_in/google_sign_in.dart';
import 'package:raydar_mobile/core/config/config.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/notifications/notifications.dart';
import 'package:raydar_mobile/core/routing/app_router.dart';
import 'package:raydar_mobile/core/storage/storage.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/features/dashboard/data/dashboard_repository.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';
import 'package:raydar_mobile/features/review_queue/data/review_queue_repository.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';
import 'package:raydar_mobile/firebase_options.dart';

final sl = GetIt.instance;

@pragma('vm:entry-point')
Future<void> _firebaseMessagingBackgroundHandler(RemoteMessage message) async {
  await Firebase.initializeApp(options: DefaultFirebaseOptions.currentPlatform);
  AppLogger.info('Background FCM received: ${message.messageId}');
}

Future<void> setupDependencies() async {
  await Firebase.initializeApp(options: DefaultFirebaseOptions.currentPlatform);
  FirebaseMessaging.onBackgroundMessage(_firebaseMessagingBackgroundHandler);

  // Storage
  sl.registerLazySingleton<SecureStorageService>(() => SecureStorageService());

  // Network
  sl.registerLazySingleton<DioClient>(() => DioClient());

  // Notifications
  sl.registerLazySingleton<NotificationService>(() => NotificationService());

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

  sl.registerLazySingleton<SenderRepository>(
    () => SenderRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<SettingsRepository>(
    () => SettingsRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<DashboardRepository>(
    () => DashboardRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<TransactionRepository>(
    () => TransactionRepository(dio: sl<DioClient>().dio),
  );

  sl.registerLazySingleton<ReviewQueueRepository>(
    () => ReviewQueueRepository(dio: sl<DioClient>().dio),
  );

  // App-level cubits
  sl.registerLazySingleton<AuthCubit>(
    () => AuthCubit(
      repository: sl<AuthRepository>(),
      notifications: sl<NotificationService>(),
    ),
  );

  // Interceptor wiring (imperative — not a get_it registration)
  sl<DioClient>().addInterceptor(
    AuthInterceptor(
      storage: sl<SecureStorageService>(),
      dio: sl<DioClient>().dio,
      onForceLogout: sl<AuthCubit>().onUnauthenticated,
    ),
  );

  sl.registerLazySingleton<GoRouter>(() => buildRouter(sl<AuthCubit>()));

  unawaited(
    sl<NotificationService>()
        .initialize(onDeepLink: sl<GoRouter>().go)
        .catchError((Object err, stack) {
          AppLogger.error(
            'Failed to initialize NotificationService',
            err,
            stack as StackTrace,
          );
        }),
  );

  // Check existing session before launch
  // TODO: remove this once we have a proper splash/loading screen
  // await sl<AuthCubit>().logout();
  await sl<AuthCubit>().checkAuthStatus();
}
