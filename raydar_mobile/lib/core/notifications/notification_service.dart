import 'dart:async';
import 'dart:convert';
import 'dart:io';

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
  void Function(String path)? _onDeepLink;
  String? _currentTopic;
  bool _initialized = false;
  bool _permissionRequested = false;
  Future<void> _topicQueue = Future.value();

  /// Sets up FCM listeners and the local-notifications plugin. Safe to call
  /// multiple times — subsequent calls are no-ops.
  Future<void> initialize({
    required void Function(String path) onDeepLink,
  }) async {
    if (_initialized) return;
    _initialized = true;
    _onDeepLink = onDeepLink;

    await _configureLocalNotifications();

    _onMessageSub = FirebaseMessaging.onMessage.listen(
      _handleForegroundMessage,
    );
    _onOpenedSub = FirebaseMessaging.onMessageOpenedApp.listen(
      _handleNotificationTap,
    );

    final initial = await _messaging.getInitialMessage();
    if (initial != null) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        _handleNotificationTap(initial);
      });
    }
  }

  /// Subscribes the device to [topic], unsubscribing any previous topic.
  /// Also triggers the OS permission prompt on first call.
  Future<void> attachTo(String topic) {
    if (topic.isEmpty) {
      AppLogger.warning('attachTo called with empty topic — skipping');
      return Future.value();
    }
    return _enqueue(() => _attachTo(topic));
  }

  /// Unsubscribes the device from the current topic, if any.
  Future<void> detach() => _enqueue(_detach);

  Future<void> _enqueue(Future<void> Function() op) {
    final next = _topicQueue.then((_) => op()).catchError((Object err, stack) {
      AppLogger.error('Topic queue operation failed', err, stack as StackTrace);
    });
    _topicQueue = next;
    return next;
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

    if (!_permissionRequested) {
      _permissionRequested = true;
      try {
        await _messaging.requestPermission();
      } catch (err, stack) {
        AppLogger.error('Failed to request FCM permission', err, stack);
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
    const darwin = DarwinInitializationSettings(
      requestAlertPermission: false,
      requestBadgePermission: false,
      requestSoundPermission: false,
    );
    await _localNotifications.initialize(
      settings: const InitializationSettings(android: android, iOS: darwin),
      onDidReceiveNotificationResponse: _handleLocalNotificationTap,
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

  Future<void> _handleForegroundMessage(RemoteMessage message) async {
    final notification = message.notification;
    final title = notification?.title ?? message.data['title'];
    final body = notification?.body ?? message.data['body'];
    if (title == null && body == null) return;

    await _localNotifications.show(
      id: message.hashCode,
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

  void _handleNotificationTap(RemoteMessage message) {
    final path = resolveNotificationRoute(message.data);
    if (path != null) _onDeepLink?.call(path);
  }

  void _handleLocalNotificationTap(NotificationResponse response) {
    final raw = response.payload;
    if (raw == null || raw.isEmpty) return;
    try {
      final decoded = jsonDecode(raw);
      if (decoded is! Map) return;
      final data = Map<String, dynamic>.from(decoded);
      final path = resolveNotificationRoute(data);
      if (path != null) _onDeepLink?.call(path);
    } catch (err, stack) {
      AppLogger.error('Failed to decode notification payload', err, stack);
    }
  }
}
