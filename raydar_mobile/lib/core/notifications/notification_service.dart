import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';
import 'package:raydar_mobile/core/notifications/notification_route_resolver.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';

class NotificationService {
  NotificationService({
    FirebaseMessaging? messaging,
    FlutterLocalNotificationsPlugin? localNotifications,
  }) : _messaging = messaging ?? FirebaseMessaging.instance,
       _localNotifications =
           localNotifications ?? FlutterLocalNotificationsPlugin();

  static const _androidChannelId = 'raydar_alerts';
  static const _androidChannelName = 'Raydar Alerts';
  static const _androidChannelDescription =
      'Transaction, review, and spending alerts';

  final FirebaseMessaging _messaging;
  final FlutterLocalNotificationsPlugin _localNotifications;

  StreamSubscription<RemoteMessage>? _onMessageSub;
  StreamSubscription<RemoteMessage>? _onOpenedSub;
  // Set by [initialize] — resolves the circular dep between
  // NotificationService → GoRouter → AuthCubit → NotificationService.
  void Function(String path)? _onDeepLink;
  String? _currentTopic;
  bool _initialized = false;
  Future<void> _topicQueue = Future.value();

  Future<void> initialize({
    required void Function(String path) onDeepLink,
  }) async {
    if (_initialized) return;
    _onDeepLink = onDeepLink;

    await _configureLocalNotifications();

    _onMessageSub = FirebaseMessaging.onMessage.listen(handleForegroundMessage);
    _onOpenedSub = FirebaseMessaging.onMessageOpenedApp.listen(
      handleNotificationTap,
    );

    final initial = await _messaging.getInitialMessage();
    if (initial != null) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        handleNotificationTap(initial);
      });
    }

    _initialized = true;
  }

  Future<void> requestPermission() async {
    try {
      await _messaging.requestPermission();
    } catch (err, stack) {
      AppLogger.error('Failed to request FCM permission', err, stack);
    }
  }

  Future<AuthorizationStatus> authorizationStatus() async {
    final settings = await _messaging.getNotificationSettings();
    return settings.authorizationStatus;
  }

  /// Subscribes to [topic], unsubscribing the previous one.
  Future<void> attachTo(String topic) {
    if (topic.isEmpty) {
      AppLogger.warning('attachTo called with empty topic — skipping');
      return Future.value();
    }
    return _enqueue(() => _attachTo(topic));
  }

  Future<void> detach() => _enqueue(_detach);

  Future<void> _enqueue(Future<void> Function() op) {
    _topicQueue = _topicQueue.then((_) => op()).catchError((
      Object err,
      StackTrace stack,
    ) {
      AppLogger.error('Topic queue operation failed', err, stack);
    });
    return _topicQueue;
  }

  Future<void> _attachTo(String topic) async {
    if (topic == _currentTopic) return;

    final previous = _currentTopic;
    _currentTopic = topic;

    if (previous != null) {
      try {
        await _messaging.unsubscribeFromTopic(previous);
      } catch (err, stack) {
        AppLogger.error('Failed to unsubscribe from FCM topic', err, stack);
      }
    }

    try {
      await _messaging.subscribeToTopic(topic);
      AppLogger.info('Subscribed to FCM topic: $topic');
    } catch (err, stack) {
      AppLogger.error('Failed to subscribe to FCM topic', err, stack);
    }
  }

  Future<void> _detach() async {
    final previous = _currentTopic;
    if (previous == null) return;
    _currentTopic = null;
    try {
      await _messaging.unsubscribeFromTopic(previous);
      AppLogger.info('Unsubscribed from FCM topic: $previous');
    } catch (err, stack) {
      AppLogger.error('Failed to unsubscribe from FCM topic', err, stack);
    }
  }

  Future<void> dispose() async {
    await _onMessageSub?.cancel();
    await _onOpenedSub?.cancel();
    _onMessageSub = null;
    _onOpenedSub = null;
  }

  Future<void> _configureLocalNotifications() async {
    const android = AndroidInitializationSettings('@mipmap/ic_launcher');
    // iOS permission is driven by [requestPermission] — don't duplicate the
    // prompt here.
    const darwin = DarwinInitializationSettings(
      requestAlertPermission: false,
      requestBadgePermission: false,
      requestSoundPermission: false,
    );
    await _localNotifications.initialize(
      settings: const InitializationSettings(android: android, iOS: darwin),
      onDidReceiveNotificationResponse: handleLocalNotificationTap,
    );

    if (Platform.isAndroid) {
      const channel = AndroidNotificationChannel(
        _androidChannelId,
        _androidChannelName,
        description: _androidChannelDescription,
        importance: Importance.max,
      );
      await _localNotifications
          .resolvePlatformSpecificImplementation<
            AndroidFlutterLocalNotificationsPlugin
          >()
          ?.createNotificationChannel(channel);
    }
  }

  @visibleForTesting
  set onDeepLinkForTesting(void Function(String path) callback) {
    _onDeepLink = callback;
  }

  @visibleForTesting
  Future<void> handleForegroundMessage(RemoteMessage message) async {
    final notification = message.notification;
    final title = notification?.title ?? message.data['title'] as String?;
    final body = notification?.body ?? message.data['body'] as String?;
    if (title == null && body == null) return;

    await _localNotifications.show(
      // Clamp the FCM messageId hash to 32-bit positive for Android's int id.
      id: (message.messageId ?? '').hashCode & 0x7FFFFFFF,
      title: title,
      body: body,
      notificationDetails: const NotificationDetails(
        android: AndroidNotificationDetails(
          _androidChannelId,
          _androidChannelName,
          channelDescription: _androidChannelDescription,
          importance: Importance.max,
          priority: Priority.high,
        ),
        iOS: DarwinNotificationDetails(),
      ),
      payload: jsonEncode(message.data),
    );
  }

  @visibleForTesting
  void handleNotificationTap(RemoteMessage message) => _routeTo(message.data);

  @visibleForTesting
  void handleLocalNotificationTap(NotificationResponse response) {
    final raw = response.payload;
    if (raw == null || raw.isEmpty) return;
    try {
      final decoded = jsonDecode(raw);
      if (decoded is Map) _routeTo(Map<String, dynamic>.from(decoded));
    } catch (err, stack) {
      AppLogger.error('Failed to decode notification payload', err, stack);
    }
  }

  void _routeTo(Map<String, dynamic> data) {
    final path = resolveNotificationRoute(data);
    if (path != null) _onDeepLink?.call(path);
  }
}

// Runs in a separate isolate: initializes Firebase itself and uses
// debugPrint since AppLogger's devtools channel is bound to the main
// isolate. The FCM `notification` block is rendered by the OS, so we
// don't re-show via flutter_local_notifications here.
@pragma('vm:entry-point')
Future<void> firebaseMessagingBackgroundHandler(RemoteMessage message) async {
  await Firebase.initializeApp();
  debugPrint('Background FCM received: ${message.messageId}');
}
