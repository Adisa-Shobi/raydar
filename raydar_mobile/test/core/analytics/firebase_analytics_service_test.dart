import 'package:firebase_analytics/firebase_analytics.dart';
import 'package:firebase_crashlytics/firebase_crashlytics.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/analytics/firebase_analytics_service.dart';

class MockFirebaseAnalytics extends Mock implements FirebaseAnalytics {}

class MockFirebaseCrashlytics extends Mock implements FirebaseCrashlytics {}

void main() {
  late MockFirebaseAnalytics mockAnalytics;
  late MockFirebaseCrashlytics mockCrashlytics;
  late FirebaseAnalyticsService service;

  setUp(() {
    mockAnalytics = MockFirebaseAnalytics();
    mockCrashlytics = MockFirebaseCrashlytics();
    when(
      () => mockAnalytics.setAnalyticsCollectionEnabled(any()),
    ).thenAnswer((_) async {});
  });

  group('FirebaseAnalyticsService (debugMode = false)', () {
    setUp(() {
      service = FirebaseAnalyticsService(
        analytics: mockAnalytics,
        crashlytics: mockCrashlytics,
        debugMode: false,
      );
    });

    test('track calls logEvent', () async {
      when(
        () => mockAnalytics.logEvent(
          name: any(named: 'name'),
          parameters: any(named: 'parameters'),
        ),
      ).thenAnswer((_) async {});

      await service.track('test_event', {'key': 'value'});

      verify(
        () => mockAnalytics.logEvent(
          name: 'test_event',
          parameters: {'key': 'value'},
        ),
      ).called(1);
    });

    test('identify calls setUserId and setUserIdentifier', () async {
      when(
        () => mockAnalytics.setUserId(id: any(named: 'id')),
      ).thenAnswer((_) async {});
      when(
        () => mockCrashlytics.setUserIdentifier(any()),
      ).thenAnswer((_) async {});

      await service.identify('user-123');

      verify(() => mockAnalytics.setUserId(id: 'user-123')).called(1);
      verify(() => mockCrashlytics.setUserIdentifier('user-123')).called(1);
    });

    group('setContext', () {
      test('does nothing when debugMode is true', () async {
        final debugService = FirebaseAnalyticsService(
          analytics: mockAnalytics,
          crashlytics: mockCrashlytics,
          debugMode: true,
        );

        await debugService.setContext('key', 'value');
        verifyNever(() => mockCrashlytics.setCustomKey(any(), any()));
      });

      test('calls setCustomKey when debugMode is false', () async {
        when(
          () => mockCrashlytics.setCustomKey(any(), any()),
        ).thenAnswer((_) async {});
        await service.setContext('test_key', 'test_value');
        verify(
          () => mockCrashlytics.setCustomKey('test_key', 'test_value'),
        ).called(1);
      });
    });

    test('setProperty calls setUserProperty', () async {
      when(
        () => mockAnalytics.setUserProperty(
          name: any(named: 'name'),
          value: any(named: 'value'),
        ),
      ).thenAnswer((_) async {});

      await service.setProperty('theme', 'dark');

      verify(
        () => mockAnalytics.setUserProperty(name: 'theme', value: 'dark'),
      ).called(1);
    });

    test(
      'reset calls setUserId and setUserIdentifier with empty string',
      () async {
        when(
          () => mockAnalytics.setUserId(id: any(named: 'id')),
        ).thenAnswer((_) async {});
        when(
          () => mockCrashlytics.setUserIdentifier(any()),
        ).thenAnswer((_) async {});

        await service.reset();

        verify(() => mockAnalytics.setUserId(id: null)).called(1);
        verify(() => mockCrashlytics.setUserIdentifier("")).called(1);
      },
    );
  });

  group('FirebaseAnalyticsService (debugMode = true)', () {
    setUp(() {
      service = FirebaseAnalyticsService(
        analytics: mockAnalytics,
        crashlytics: mockCrashlytics,
        debugMode: true,
      );
    });

    test('disables collection on init', () {
      verify(
        () => mockAnalytics.setAnalyticsCollectionEnabled(false),
      ).called(1);
    });

    test('does not call track', () async {
      await service.track('test_event');
      verifyNever(() => mockAnalytics.logEvent(name: any(named: 'name')));
    });

    test('does not call identify', () async {
      await service.identify('user-123');
      verifyNever(() => mockAnalytics.setUserId(id: any(named: 'id')));
    });

    test('does not call setProperty', () async {
      await service.setProperty('theme', 'dark');
      verifyNever(
        () => mockAnalytics.setUserProperty(
          name: any(named: 'name'),
          value: any(named: 'value'),
        ),
      );
    });

    test('does not call reset', () async {
      await service.reset();
      verifyNever(() => mockAnalytics.setUserId(id: any(named: 'id')));
    });
  });
}
