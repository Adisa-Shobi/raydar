import 'dart:async';

// Imported so the plugin auto-registers; pulls PBKDF2 off the UI thread.
// ignore: unused_import
import 'package:cryptography_flutter/cryptography_flutter.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_crashlytics/firebase_crashlytics.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'app.dart';

void main() {
  runZonedGuarded(
    () async {
      WidgetsFlutterBinding.ensureInitialized();

      // Transparent system bars with dark icons to match the light theme.
      SystemChrome.setSystemUIOverlayStyle(
        const SystemUiOverlayStyle(
          statusBarColor: Colors.transparent,
          statusBarIconBrightness: Brightness.dark,
          systemNavigationBarColor: Colors.transparent,
          systemNavigationBarIconBrightness: Brightness.dark,
          systemNavigationBarContrastEnforced: false,
        ),
      );

      FlutterError.onError = (details) {
        AppLogger.error(
          'Flutter framework error',
          details.exception,
          details.stack,
        );
        if (!kDebugMode && Firebase.apps.isNotEmpty) {
          FirebaseCrashlytics.instance.recordFlutterFatalError(details);
        }
      };

      PlatformDispatcher.instance.onError = (error, stack) {
        AppLogger.error('Platform error', error, stack);
        if (!kDebugMode && Firebase.apps.isNotEmpty) {
          FirebaseCrashlytics.instance.recordError(error, stack, fatal: true);
        }
        return true;
      };

      await setupDependencies();

      runApp(const App());
    },
    (error, stack) {
      AppLogger.error('Unhandled error', error, stack);
    },
  );
}
