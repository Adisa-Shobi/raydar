import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:raydar_mobile/core/models/models.dart';

enum NotificationSettingsStatus {
  initial,
  loading,
  loaded,
  saving,
  saved,
  failure,
}

class NotificationSettingsState {
  const NotificationSettingsState({
    this.status = NotificationSettingsStatus.initial,
    this.original,
    this.current,
    this.currencySymbol = '\$',
    this.errorMessage,
    this.osStatus,
  });

  final NotificationSettingsStatus status;
  final NotificationPreferences? original;
  final NotificationPreferences? current;
  final String currencySymbol;
  final String? errorMessage;
  final AuthorizationStatus? osStatus;

  bool get hasChanges => original != current;

  bool get isLoaded => current != null;

  bool get osAuthorized =>
      osStatus == AuthorizationStatus.authorized ||
      osStatus == AuthorizationStatus.provisional;

  NotificationSettingsState copyWith({
    NotificationSettingsStatus? status,
    NotificationPreferences? original,
    NotificationPreferences? current,
    String? currencySymbol,
    String? errorMessage,
    AuthorizationStatus? osStatus,
  }) {
    return NotificationSettingsState(
      status: status ?? this.status,
      original: original ?? this.original,
      current: current ?? this.current,
      currencySymbol: currencySymbol ?? this.currencySymbol,
      errorMessage: errorMessage,
      osStatus: osStatus ?? this.osStatus,
    );
  }
}
