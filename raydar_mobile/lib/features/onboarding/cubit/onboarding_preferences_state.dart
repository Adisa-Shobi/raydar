import 'package:raydar_mobile/core/models/models.dart';

enum OnboardingPreferencesStatus {
  initial,
  loading,
  ready,
  submitting,
  done,
  failure,
}

class OnboardingPreferencesState {
  const OnboardingPreferencesState({
    this.status = OnboardingPreferencesStatus.initial,
    this.currencies = const [],
    this.baseCurrency = 'USD',
    this.weeklyBrief = true,
    this.spendingAlerts = true,
    this.largeTransactionThreshold = 100,
    this.monthlySpendingLimit = 0,
    this.reviewNeeded = false,
    this.errorMessage,
  });

  final OnboardingPreferencesStatus status;
  final List<Currency> currencies;
  final String baseCurrency;
  final bool weeklyBrief;
  final bool spendingAlerts;
  final double largeTransactionThreshold;
  final double monthlySpendingLimit;
  final bool reviewNeeded;
  final String? errorMessage;

  /// Symbol for the currently selected currency (e.g. "$", "€").
  String get currencySymbol {
    final match = currencies.where((c) => c.code == baseCurrency).firstOrNull;
    return match?.symbol ?? '\$';
  }

  OnboardingPreferencesState copyWith({
    OnboardingPreferencesStatus? status,
    List<Currency>? currencies,
    String? baseCurrency,
    bool? weeklyBrief,
    bool? spendingAlerts,
    double? largeTransactionThreshold,
    double? monthlySpendingLimit,
    bool? reviewNeeded,
    String? errorMessage,
  }) {
    return OnboardingPreferencesState(
      status: status ?? this.status,
      currencies: currencies ?? this.currencies,
      baseCurrency: baseCurrency ?? this.baseCurrency,
      weeklyBrief: weeklyBrief ?? this.weeklyBrief,
      spendingAlerts: spendingAlerts ?? this.spendingAlerts,
      largeTransactionThreshold:
          largeTransactionThreshold ?? this.largeTransactionThreshold,
      monthlySpendingLimit: monthlySpendingLimit ?? this.monthlySpendingLimit,
      reviewNeeded: reviewNeeded ?? this.reviewNeeded,
      errorMessage: errorMessage,
    );
  }
}
