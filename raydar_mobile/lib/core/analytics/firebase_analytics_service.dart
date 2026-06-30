import 'dart:async';
import 'package:firebase_analytics/firebase_analytics.dart';
import 'package:flutter/foundation.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:firebase_crashlytics/firebase_crashlytics.dart';

import 'analytics_service.dart';

class FirebaseAnalyticsService implements AnalyticsService {
  final FirebaseAnalytics _analytics;
  final FirebaseCrashlytics _crashlytics;
  final bool _debugMode;

  FirebaseAnalyticsService({
    FirebaseAnalytics? analytics,
    FirebaseCrashlytics? crashlytics,
    bool debugMode = kDebugMode,
  }) : _analytics = analytics ?? FirebaseAnalytics.instance,
       _crashlytics = crashlytics ?? FirebaseCrashlytics.instance,
       _debugMode = debugMode {
    if (_debugMode) {
      unawaited(_analytics.setAnalyticsCollectionEnabled(false));
      AppLogger.info('Firebase Analytics disabled in debug mode.');
    }
  }

  void _fireAndForget(Future<void> future, String errorContext) {
    unawaited(
      future.catchError((Object err, StackTrace st) {
        AppLogger.error('$errorContext error', err, st);
      }),
    );
  }

  @override
  Future<void> track(
    String eventName, [
    Map<String, Object>? properties,
  ]) async {
    if (_debugMode) return;
    _fireAndForget(
      _analytics.logEvent(name: eventName, parameters: properties),
      'Analytics track',
    );
  }

  @override
  Future<void> identify(String userId) async {
    if (_debugMode) return;
    _fireAndForget(_analytics.setUserId(id: userId), 'Analytics identify');
    _fireAndForget(
      _crashlytics.setUserIdentifier(userId),
      'Crashlytics identify',
    );
  }

  @override
  Future<void> setContext(String key, String value) async {
    if (_debugMode) return;
    _fireAndForget(
      _crashlytics.setCustomKey(key, value),
      'Crashlytics setCustomKey',
    );
  }

  @override
  Future<void> setProperty(String key, Object? value) async {
    if (_debugMode) return;
    _fireAndForget(
      _analytics.setUserProperty(name: key, value: value?.toString()),
      'Analytics setProperty',
    );
  }

  @override
  Future<void> reset() async {
    if (_debugMode) return;
    _fireAndForget(_analytics.setUserId(id: null), 'Analytics reset');
    _fireAndForget(_crashlytics.setUserIdentifier(""), 'Crashlytics reset');
  }
}
