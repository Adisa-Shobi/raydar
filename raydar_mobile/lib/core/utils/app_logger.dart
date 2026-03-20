import 'dart:developer' as developer;

abstract final class AppLogger {
  static void info(String message) {
    developer.log(message, level: 0, name: 'raydar_mobile');
  }

  static void warning(String message) {
    developer.log(message, level: 900, name: 'raydar_mobile');
  }

  static void error(String message, [Object? error, StackTrace? stackTrace]) {
    developer.log(
      message,
      level: 1000,
      name: 'raydar_mobile',
      error: error,
      stackTrace: stackTrace,
    );
  }
}
