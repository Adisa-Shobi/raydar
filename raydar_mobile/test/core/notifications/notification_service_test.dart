import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/notifications/notification_service.dart';

class _MockFirebaseMessaging extends Mock implements FirebaseMessaging {}

class _MockLocalNotifications extends Mock
    implements FlutterLocalNotificationsPlugin {}

class _FakeNotificationSettings extends Fake implements NotificationSettings {}

class _AuthStatusSettings extends Fake implements NotificationSettings {
  _AuthStatusSettings(this.authorizationStatus);

  @override
  final AuthorizationStatus authorizationStatus;
}

void main() {
  late _MockFirebaseMessaging messaging;
  late _MockLocalNotifications localNotifications;

  setUpAll(() {
    registerFallbackValue(const NotificationDetails());
  });

  setUp(() {
    messaging = _MockFirebaseMessaging();
    localNotifications = _MockLocalNotifications();

    when(() => messaging.subscribeToTopic(any())).thenAnswer((_) async {});
    when(() => messaging.unsubscribeFromTopic(any())).thenAnswer((_) async {});
    when(
      () => messaging.requestPermission(),
    ).thenAnswer((_) async => _FakeNotificationSettings());
    when(
      () => localNotifications.show(
        id: any(named: 'id'),
        title: any(named: 'title'),
        body: any(named: 'body'),
        notificationDetails: any(named: 'notificationDetails'),
        payload: any(named: 'payload'),
      ),
    ).thenAnswer((_) async {});
  });

  NotificationService buildService() => NotificationService(
    messaging: messaging,
    localNotifications: localNotifications,
  );

  group('NotificationService.attachTo', () {
    test('subscribes to the topic without requesting permission', () async {
      final service = buildService();

      await service.attachTo('user-1-alerts');

      verify(() => messaging.subscribeToTopic('user-1-alerts')).called(1);
      verifyNever(() => messaging.unsubscribeFromTopic(any()));
      verifyNever(() => messaging.requestPermission());
    });

    test('does not re-subscribe when the same topic is passed again', () async {
      final service = buildService();

      await service.attachTo('user-1-alerts');
      clearInteractions(messaging);

      await service.attachTo('user-1-alerts');

      verifyNever(() => messaging.subscribeToTopic(any()));
      verifyNever(() => messaging.unsubscribeFromTopic(any()));
    });

    test('unsubscribes from the previous topic when switching users', () async {
      final service = buildService();
      await service.attachTo('user-1-alerts');
      clearInteractions(messaging);

      await service.attachTo('user-2-alerts');

      verify(() => messaging.unsubscribeFromTopic('user-1-alerts')).called(1);
      verify(() => messaging.subscribeToTopic('user-2-alerts')).called(1);
    });

    test('ignores empty topics', () async {
      final service = buildService();

      await service.attachTo('');

      verifyNever(() => messaging.subscribeToTopic(any()));
      verifyNever(() => messaging.requestPermission());
    });
  });

  group('NotificationService.requestPermission', () {
    test('calls through to FirebaseMessaging', () async {
      final service = buildService();

      await service.requestPermission();

      verify(() => messaging.requestPermission()).called(1);
    });
  });

  group('NotificationService.authorizationStatus', () {
    test('returns the OS authorization status', () async {
      final service = buildService();
      when(() => messaging.getNotificationSettings()).thenAnswer(
        (_) async => _AuthStatusSettings(AuthorizationStatus.denied),
      );

      expect(await service.authorizationStatus(), AuthorizationStatus.denied);
    });
  });

  group('NotificationService.detach', () {
    test('unsubscribes from the current topic', () async {
      final service = buildService();
      await service.attachTo('user-1-alerts');
      clearInteractions(messaging);

      await service.detach();

      verify(() => messaging.unsubscribeFromTopic('user-1-alerts')).called(1);
    });

    test('is a no-op when no topic is attached', () async {
      final service = buildService();

      await service.detach();

      verifyNever(() => messaging.unsubscribeFromTopic(any()));
    });

    test('clears the attached topic so next attach re-subscribes', () async {
      final service = buildService();
      await service.attachTo('user-1-alerts');
      await service.detach();
      clearInteractions(messaging);

      await service.attachTo('user-1-alerts');

      verify(() => messaging.subscribeToTopic('user-1-alerts')).called(1);
    });
  });

  group('NotificationService.handleForegroundMessage', () {
    test('shows a local notification using the notification block', () async {
      final service = buildService();
      final message = RemoteMessage(
        messageId: 'msg-1',
        notification: const RemoteNotification(title: 'Hi', body: 'There'),
      );

      await service.handleForegroundMessage(message);

      verify(
        () => localNotifications.show(
          id: any(named: 'id'),
          title: 'Hi',
          body: 'There',
          notificationDetails: any(named: 'notificationDetails'),
          payload: any(named: 'payload'),
        ),
      ).called(1);
    });

    test(
      'falls back to data.title/data.body when notification is null',
      () async {
        final service = buildService();
        final message = RemoteMessage(
          messageId: 'msg-2',
          data: const {'title': 'DataTitle', 'body': 'DataBody'},
        );

        await service.handleForegroundMessage(message);

        verify(
          () => localNotifications.show(
            id: any(named: 'id'),
            title: 'DataTitle',
            body: 'DataBody',
            notificationDetails: any(named: 'notificationDetails'),
            payload: any(named: 'payload'),
          ),
        ).called(1);
      },
    );

    test('drops messages with no title or body', () async {
      final service = buildService();

      await service.handleForegroundMessage(RemoteMessage(messageId: 'msg-3'));

      verifyNever(
        () => localNotifications.show(
          id: any(named: 'id'),
          title: any(named: 'title'),
          body: any(named: 'body'),
          notificationDetails: any(named: 'notificationDetails'),
          payload: any(named: 'payload'),
        ),
      );
    });

    test('clamps notification id to 32-bit positive range', () async {
      final service = buildService();
      await service.handleForegroundMessage(
        RemoteMessage(
          messageId: 'msg-very-long-identifier-that-hashes-big',
          notification: const RemoteNotification(title: 't', body: 'b'),
        ),
      );

      final captured =
          verify(
                () => localNotifications.show(
                  id: captureAny(named: 'id'),
                  title: any(named: 'title'),
                  body: any(named: 'body'),
                  notificationDetails: any(named: 'notificationDetails'),
                  payload: any(named: 'payload'),
                ),
              ).captured.single
              as int;

      expect(captured, inInclusiveRange(0, 0x7FFFFFFF));
    });
  });

  group('NotificationService tap handlers', () {
    test('handleNotificationTap fires onDeepLink for a valid route', () {
      final service = buildService();
      String? routed;
      service.onDeepLinkForTesting = (p) => routed = p;

      service.handleNotificationTap(
        RemoteMessage(data: const {'route': '/transactions/42'}),
      );

      expect(routed, '/transactions/42');
    });

    test('handleLocalNotificationTap decodes payload and routes', () {
      final service = buildService();
      String? routed;
      service.onDeepLinkForTesting = (p) => routed = p;

      service.handleLocalNotificationTap(
        const NotificationResponse(
          notificationResponseType:
              NotificationResponseType.selectedNotification,
          payload: '{"route":"/review-queue"}',
        ),
      );

      expect(routed, '/review-queue');
    });

    test('handleLocalNotificationTap swallows malformed JSON', () {
      final service = buildService();
      String? routed;
      service.onDeepLinkForTesting = (p) => routed = p;

      service.handleLocalNotificationTap(
        const NotificationResponse(
          notificationResponseType:
              NotificationResponseType.selectedNotification,
          payload: 'not-json',
        ),
      );

      expect(routed, isNull);
    });
  });
}
