import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/settings/cubit/notification_settings_state.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';

class NotificationSettingsCubit extends Cubit<NotificationSettingsState> {
  NotificationSettingsCubit({required SettingsRepository repository})
    : _repo = repository,
      super(const NotificationSettingsState());

  final SettingsRepository _repo;

  Future<void> loadSettings() async {
    emit(state.copyWith(status: NotificationSettingsStatus.loading));
    try {
      final settings = await _repo.fetchSettings();
      if (isClosed) return;

      // Currency symbol is cosmetic — don't block loading if it fails.
      var symbol = '\$';
      try {
        final currencies = await _repo.fetchCurrencies();
        symbol =
            currencies
                .where((c) => c.code == settings.baseCurrency)
                .firstOrNull
                ?.symbol ??
            '\$';
      } catch (_) {
        // Fall back to default symbol.
      }
      if (isClosed) return;

      emit(
        state.copyWith(
          status: NotificationSettingsStatus.loaded,
          original: settings.notificationPreferences,
          current: settings.notificationPreferences,
          currencySymbol: symbol,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: NotificationSettingsStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  void toggleWeeklyBrief() {
    final c = state.current;
    if (c == null) return;
    emit(state.copyWith(current: c.copyWith(weeklyBrief: !c.weeklyBrief)));
  }

  void toggleSpendingAlerts() {
    final c = state.current;
    if (c == null) return;
    emit(
      state.copyWith(current: c.copyWith(spendingAlerts: !c.spendingAlerts)),
    );
  }

  void updateThreshold(double value) {
    final c = state.current;
    if (c == null) return;
    emit(state.copyWith(current: c.copyWith(largeTransactionThreshold: value)));
  }

  void updateMonthlySpendingLimit(double value) {
    final c = state.current;
    if (c == null) return;
    emit(state.copyWith(current: c.copyWith(monthlySpendingLimit: value)));
  }

  void toggleReviewNeeded() {
    final c = state.current;
    if (c == null) return;
    emit(state.copyWith(current: c.copyWith(reviewNeeded: !c.reviewNeeded)));
  }

  Future<void> save() async {
    final c = state.current;
    if (c == null || !state.hasChanges) return;

    emit(state.copyWith(status: NotificationSettingsStatus.saving));
    try {
      final updated = await _repo.updateSettings({
        'notification_preferences': c.toJson(),
      });
      if (isClosed) return;
      emit(
        state.copyWith(
          status: NotificationSettingsStatus.saved,
          original: updated.notificationPreferences,
          current: updated.notificationPreferences,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to save notification settings', e, null);
      emit(
        state.copyWith(
          status: NotificationSettingsStatus.loaded,
          errorMessage: e.message,
        ),
      );
    }
  }
}
