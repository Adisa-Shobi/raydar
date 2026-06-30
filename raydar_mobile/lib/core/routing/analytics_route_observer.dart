import 'dart:async';
import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/analytics/analytics_service.dart';
import 'package:raydar_mobile/core/analytics/analytics_events.dart';

class AnalyticsRouteObserver extends NavigatorObserver {
  AnalyticsRouteObserver({required this.analytics});

  final AnalyticsService analytics;

  void _sendScreenView(Route<dynamic> route) {
    if (route is PageRoute) {
      final screenName = route.settings.name;
      if (screenName != null && screenName.isNotEmpty) {
        unawaited(analytics.setContext('last_screen', screenName));
        unawaited(
          analytics.track(AnalyticsEvents.screenViewed, {
            AnalyticsParams.screen: screenName,
          }),
        );
      }
    }
  }

  @override
  void didPush(Route<dynamic> route, Route<dynamic>? previousRoute) {
    super.didPush(route, previousRoute);
    _sendScreenView(route);
  }

  @override
  void didReplace({Route<dynamic>? newRoute, Route<dynamic>? oldRoute}) {
    super.didReplace(newRoute: newRoute, oldRoute: oldRoute);
    if (newRoute != null) {
      _sendScreenView(newRoute);
    }
  }

  @override
  void didPop(Route<dynamic> route, Route<dynamic>? previousRoute) {
    super.didPop(route, previousRoute);
    if (previousRoute != null) {
      _sendScreenView(previousRoute);
    }
  }
}
