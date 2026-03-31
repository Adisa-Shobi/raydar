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
  });

  final NotificationSettingsStatus status;
  final NotificationPreferences? original;
  final NotificationPreferences? current;
  final String currencySymbol;
  final String? errorMessage;

  bool get hasChanges => original != current;

  bool get isLoaded => current != null;

  NotificationSettingsState copyWith({
    NotificationSettingsStatus? status,
    NotificationPreferences? original,
    NotificationPreferences? current,
    String? currencySymbol,
    String? errorMessage,
  }) {
    return NotificationSettingsState(
      status: status ?? this.status,
      original: original ?? this.original,
      current: current ?? this.current,
      currencySymbol: currencySymbol ?? this.currencySymbol,
      errorMessage: errorMessage,
    );
  }
}
