import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_preferences_state.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';

class OnboardingPreferencesCubit extends Cubit<OnboardingPreferencesState> {
  OnboardingPreferencesCubit({
    required SettingsRepository settingsRepository,
    required OnboardingRepository onboardingRepository,
    required AuthCubit authCubit,
  }) : _settingsRepo = settingsRepository,
       _onboardingRepo = onboardingRepository,
       _authCubit = authCubit,
       super(const OnboardingPreferencesState()) {
    _init();
  }

  final SettingsRepository _settingsRepo;
  final OnboardingRepository _onboardingRepo;
  final AuthCubit _authCubit;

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
      await _settingsRepo.updateSettings({
        'base_currency': state.baseCurrency,
        'notification_preferences': {
          'weekly_brief': state.weeklyBrief,
          'spending_alerts': state.spendingAlerts,
          'large_transaction_threshold': state.largeTransactionThreshold,
          'monthly_spending_limit': state.monthlySpendingLimit,
          'review_needed': state.reviewNeeded,
        },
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

    await _completeOnboarding();
    if (isClosed) return;
    emit(state.copyWith(status: OnboardingPreferencesStatus.done));
  }

  Future<void> skip() async {
    emit(state.copyWith(status: OnboardingPreferencesStatus.submitting));
    await _completeOnboarding();
    if (isClosed) return;
    emit(state.copyWith(status: OnboardingPreferencesStatus.done));
  }

  Future<void> _completeOnboarding() async {
    try {
      await _onboardingRepo.completeOnboarding();
    } on ApiException catch (e) {
      AppLogger.warning('Could not notify backend of onboarding: ${e.message}');
    }
    try {
      await _authCubit.markOnboardingComplete();
    } catch (e, stackTrace) {
      AppLogger.error(
        'Could not persist onboarding state locally',
        e,
        stackTrace,
      );
    }
  }
}
