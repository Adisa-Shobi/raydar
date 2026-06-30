import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/routing/analytics_route_observer.dart';

import 'package:raydar_mobile/core/analytics/analytics_events.dart';

import '../../helpers/mocks.dart';

void main() {
  late MockAnalyticsService mockAnalyticsService;
  late AnalyticsRouteObserver observer;

  setUp(() {
    mockAnalyticsService = MockAnalyticsService();
    observer = AnalyticsRouteObserver(analytics: mockAnalyticsService);
    when(
      () => mockAnalyticsService.track(any(), any()),
    ).thenAnswer((_) async {});
    when(
      () => mockAnalyticsService.setContext(any(), any()),
    ).thenAnswer((_) async {});
  });

  group('AnalyticsRouteObserver', () {
    test('didPush logs Screen_Viewed when route has a name', () {
      final route = MaterialPageRoute(
        builder: (_) => const SizedBox(),
        settings: const RouteSettings(name: '/home'),
      );

      observer.didPush(route, null);

      verify(
        () => mockAnalyticsService.track(AnalyticsEvents.screenViewed, {
          AnalyticsParams.screen: '/home',
        }),
      ).called(1);
    });

    test('didPop tracks screen view for previous route', () {
      final route = MaterialPageRoute(
        settings: const RouteSettings(name: '/current_route'),
        builder: (_) => const SizedBox(),
      );
      final previousRoute = MaterialPageRoute(
        settings: const RouteSettings(name: '/previous_route'),
        builder: (_) => const SizedBox(),
      );

      observer.didPop(route, previousRoute);

      verify(
        () => mockAnalyticsService.setContext('last_screen', '/previous_route'),
      ).called(1);
      verify(
        () => mockAnalyticsService.track(AnalyticsEvents.screenViewed, {
          AnalyticsParams.screen: '/previous_route',
        }),
      ).called(1);
    });

    test('didPush ignores route without name', () {
      final route = MaterialPageRoute(builder: (_) => const SizedBox());

      observer.didPush(route, null);

      verifyNever(() => mockAnalyticsService.track(any(), any()));
    });
  });
}
