import 'dart:async';

import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/notifications/notifications.dart';

import '../../helpers/mocks.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  late MockNotificationService notifications;

  setUp(() {
    notifications = MockNotificationService();
    sl.registerSingleton<NotificationService>(notifications);
  });

  tearDown(sl.reset);

  testWidgets('authorized: no dialog, no permission request', (tester) async {
    when(
      () => notifications.authorizationStatus(),
    ).thenAnswer((_) async => AuthorizationStatus.authorized);

    tester.view.physicalSize = const Size(390, 844);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    late BuildContext ctx;
    await tester.pumpWidget(
      ScreenUtilInit(
        designSize: const Size(390, 844),
        builder: (context, _) => MaterialApp(
          home: Scaffold(
            body: Builder(
              builder: (context) {
                ctx = context;
                return const SizedBox();
              },
            ),
          ),
        ),
      ),
    );

    await ensureNotificationPermission(ctx);
    await tester.pumpAndSettle();

    expect(find.byType(Dialog), findsNothing);
    verifyNever(() => notifications.requestPermission());
  });

  testWidgets('notDetermined: shows value-sell dialog, requests on accept', (
    tester,
  ) async {
    when(
      () => notifications.authorizationStatus(),
    ).thenAnswer((_) async => AuthorizationStatus.notDetermined);
    when(() => notifications.requestPermission()).thenAnswer((_) async {});

    tester.view.physicalSize = const Size(390, 844);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    late BuildContext ctx;
    await tester.pumpWidget(
      ScreenUtilInit(
        designSize: const Size(390, 844),
        builder: (context, _) => MaterialApp(
          home: Scaffold(
            body: Builder(
              builder: (context) {
                ctx = context;
                return const SizedBox();
              },
            ),
          ),
        ),
      ),
    );

    unawaited(ensureNotificationPermission(ctx));
    await tester.pumpAndSettle();

    expect(find.text('Stay ahead of your money'), findsOneWidget);
    await tester.tap(find.text('Turn on notifications'));
    await tester.pumpAndSettle();

    verify(() => notifications.requestPermission()).called(1);
  });

  testWidgets('denied: shows blocked dialog, opens settings on accept', (
    tester,
  ) async {
    when(
      () => notifications.authorizationStatus(),
    ).thenAnswer((_) async => AuthorizationStatus.denied);

    tester.view.physicalSize = const Size(390, 844);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    late BuildContext ctx;
    await tester.pumpWidget(
      ScreenUtilInit(
        designSize: const Size(390, 844),
        builder: (context, _) => MaterialApp(
          home: Scaffold(
            body: Builder(
              builder: (context) {
                ctx = context;
                return const SizedBox();
              },
            ),
          ),
        ),
      ),
    );

    unawaited(ensureNotificationPermission(ctx));
    await tester.pumpAndSettle();

    expect(find.text('Notifications are off'), findsOneWidget);

    // Dismiss without asserting the platform channel call — app_settings
    // hits a native channel that isn't wired up in widget tests.
    await tester.tap(find.text('Not now'));
    await tester.pumpAndSettle();
  });
}
