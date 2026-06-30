import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/notifications/notifications.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_preferences_state.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';

class OnboardingPreferencesCubit extends Cubit<OnboardingPreferencesState> {
  OnboardingPreferencesCubit({
    required SettingsRepository settingsRepository,
    required NotificationService notifications,
  }) : _settingsRepo = settingsRepository,
       _notifications = notifications,
       super(const OnboardingPreferencesState()) {
    _init();
  }

  final SettingsRepository _settingsRepo;
  final NotificationService _notifications;

  Future<void> _init() async {
    emit(state.copyWith(status: OnboardingPreferencesStatus.loading));
    try {
      final currencies = await _settingsRepo.fetchCurrencies();
      if (isClosed) return;
      emit(
        state.copyWith(
          status: OnboardingPreferencesStatus.ready,
          currencies: currencies,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.warning('Could not load currencies: ${e.message}');
      // Still allow the screen to function with just the default currency
      emit(state.copyWith(status: OnboardingPreferencesStatus.ready));
    }
  }

  void updateCurrency(String code) {
    emit(state.copyWith(baseCurrency: code));
  }

  void toggleWeeklyBrief() {
    emit(state.copyWith(weeklyBrief: !state.weeklyBrief));
  }

  void toggleSpendingAlerts() {
    emit(state.copyWith(spendingAlerts: !state.spendingAlerts));
  }

  void updateThreshold(double value) {
    emit(state.copyWith(largeTransactionThreshold: value));
  }

  void updateMonthlySpendingLimit(double value) {
    emit(state.copyWith(monthlySpendingLimit: value));
  }

  void toggleReviewNeeded() {
    emit(state.copyWith(reviewNeeded: !state.reviewNeeded));
  }

  Future<void> proceed() async {
    emit(state.copyWith(status: OnboardingPreferencesStatus.submitting));

    try {
      var prefs = const NotificationPreferences()
          .withLargeTransactionThreshold(state.largeTransactionThreshold)
          .withMonthlySpendingLimit(state.monthlySpendingLimit);
      if (state.weeklyBrief != prefs.weeklyBrief) {
        prefs = prefs.withWeeklyBriefToggled();
      }
      // spendingAlerts getter defaults to true on absent channels, so a simple
      // diff-toggle never writes them. Force an explicit channel either way.
      prefs = prefs.withSpendingAlertsToggled();
      if (state.spendingAlerts) prefs = prefs.withSpendingAlertsToggled();
      if (state.reviewNeeded != prefs.reviewNeeded) {
        prefs = prefs.withReviewNeededToggled();
      }
      await _settingsRepo.updateSettings({
        'base_currency': state.baseCurrency,
        'notification_preferences': prefs.toJson(),
      });
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: OnboardingPreferencesStatus.failure,
          errorMessage: e.message,
        ),
      );
      return;
    }

    if (isClosed) return;
    emit(state.copyWith(status: OnboardingPreferencesStatus.done));
    // Fire-and-forget: OS prompt overlays the next screen, no need to block
    // navigation on the user's response.
    unawaited(_notifications.requestPermission());
  }

  Future<void> skip() async {
    emit(state.copyWith(status: OnboardingPreferencesStatus.done));
  }
}
