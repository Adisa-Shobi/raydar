import 'package:app_settings/app_settings.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/widgets.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/notifications/notification_permission_dialogs.dart';
import 'package:raydar_mobile/core/notifications/notification_service.dart';

/// Single entry point for the notification permission flow. Reads the
/// current OS permission state and does the right thing for it:
/// value-sell when un-asked, guide-to-Settings when blocked, silent no-op
/// when already granted. Safe to call from anywhere in the app.
Future<void> ensureNotificationPermission(BuildContext context) async {
  final notifications = sl<NotificationService>();
  final status = await notifications.authorizationStatus();

  switch (status) {
    case AuthorizationStatus.authorized:
    case AuthorizationStatus.provisional:
      return;
    case AuthorizationStatus.notDetermined:
      if (!context.mounted) return;
      final turnOn = await showNotificationValueDialog(context);
      if (turnOn == true) await notifications.requestPermission();
    case AuthorizationStatus.denied:
      if (!context.mounted) return;
      final openSettings = await showNotificationBlockedDialog(context);
      if (openSettings == true) {
        await AppSettings.openAppSettings(type: AppSettingsType.notification);
      }
  }
}
