import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/notifications/notification_service.dart';

class _MockFirebaseMessaging extends Mock implements FirebaseMessaging {}

class _MockLocalNotifications extends Mock
    implements FlutterLocalNotificationsPlugin {}

class _FakeNotificationSettings extends Fake implements NotificationSettings {}

void main() {
  late _MockFirebaseMessaging messaging;
  late _MockLocalNotifications localNotifications;

  setUp(() {
    messaging = _MockFirebaseMessaging();
    localNotifications = _MockLocalNotifications();

    when(() => messaging.subscribeToTopic(any())).thenAnswer((_) async {});
    when(() => messaging.unsubscribeFromTopic(any())).thenAnswer((_) async {});
    when(
      () => messaging.requestPermission(),
    ).thenAnswer((_) async => _FakeNotificationSettings());
  });

  NotificationService buildService() => NotificationService(
    messaging: messaging,
    localNotifications: localNotifications,
  );

  group('NotificationService.attachTo', () {
    test(
      'subscribes to the topic and requests permission on first call',
      () async {
        final service = buildService();

        await service.attachTo('user-1-alerts');

        verify(() => messaging.requestPermission()).called(1);
        verify(() => messaging.subscribeToTopic('user-1-alerts')).called(1);
        verifyNever(() => messaging.unsubscribeFromTopic(any()));
      },
    );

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
      verifyNever(() => messaging.requestPermission());
    });

    test('ignores empty topics', () async {
      final service = buildService();

      await service.attachTo('');

      verifyNever(() => messaging.subscribeToTopic(any()));
      verifyNever(() => messaging.requestPermission());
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
}
