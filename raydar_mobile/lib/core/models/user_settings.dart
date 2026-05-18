import 'package:flutter/foundation.dart';

class NotificationPreferences {
  const NotificationPreferences({
    this.weeklyBrief = true,
    this.spendingAlerts = true,
    this.largeTransactionThreshold = 100,
    this.monthlySpendingLimit = 0,
    this.reviewNeeded = false,
  });

  final bool weeklyBrief;
  final bool spendingAlerts;
  final double largeTransactionThreshold;
  final double monthlySpendingLimit;
  final bool reviewNeeded;

  factory NotificationPreferences.fromJson(Map<String, dynamic> json) {
    return NotificationPreferences(
      weeklyBrief: json['weekly_brief'] as bool? ?? true,
      spendingAlerts: json['spending_alerts'] as bool? ?? true,
      largeTransactionThreshold:
          (json['large_transaction_threshold'] as num?)?.toDouble() ?? 100,
      monthlySpendingLimit:
          (json['monthly_spending_limit'] as num?)?.toDouble() ?? 0,
      reviewNeeded: json['review_needed'] as bool? ?? false,
    );
  }

  Map<String, dynamic> toJson() => {
    'weekly_brief': weeklyBrief,
    'spending_alerts': spendingAlerts,
    'large_transaction_threshold': largeTransactionThreshold,
    'monthly_spending_limit': monthlySpendingLimit,
    'review_needed': reviewNeeded,
  };

  NotificationPreferences copyWith({
    bool? weeklyBrief,
    bool? spendingAlerts,
    double? largeTransactionThreshold,
    double? monthlySpendingLimit,
    bool? reviewNeeded,
  }) {
    return NotificationPreferences(
      weeklyBrief: weeklyBrief ?? this.weeklyBrief,
      spendingAlerts: spendingAlerts ?? this.spendingAlerts,
      largeTransactionThreshold:
          largeTransactionThreshold ?? this.largeTransactionThreshold,
      monthlySpendingLimit: monthlySpendingLimit ?? this.monthlySpendingLimit,
      reviewNeeded: reviewNeeded ?? this.reviewNeeded,
    );
  }

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is NotificationPreferences &&
          weeklyBrief == other.weeklyBrief &&
          spendingAlerts == other.spendingAlerts &&
          largeTransactionThreshold == other.largeTransactionThreshold &&
          monthlySpendingLimit == other.monthlySpendingLimit &&
          reviewNeeded == other.reviewNeeded;

  @override
  int get hashCode => Object.hash(
    weeklyBrief,
    spendingAlerts,
    largeTransactionThreshold,
    monthlySpendingLimit,
    reviewNeeded,
  );
}

class UserSettings {
  const UserSettings({
    this.timezone = 'UTC',
    this.dateFormat = 'yyyy-MM-dd',
    this.baseCurrency = 'USD',
    this.countryOfResidence = '',
    this.countriesOfBanking = const [],
    this.notificationPreferences = const NotificationPreferences(),
  });

  final String timezone;
  final String dateFormat;
  final String baseCurrency;
  final String countryOfResidence;
  final List<String> countriesOfBanking;
  final NotificationPreferences notificationPreferences;

  factory UserSettings.fromJson(Map<String, dynamic> json) {
    final banking = json['countries_of_banking'];
    return UserSettings(
      timezone: json['timezone'] as String? ?? 'UTC',
      dateFormat: json['date_format'] as String? ?? 'yyyy-MM-dd',
      baseCurrency: json['base_currency'] as String? ?? 'USD',
      countryOfResidence: json['country_of_residence'] as String? ?? '',
      countriesOfBanking: banking is List
          ? List<String>.unmodifiable(banking.cast<String>())
          : const [],
      notificationPreferences: json['notification_preferences'] != null
          ? NotificationPreferences.fromJson(
              json['notification_preferences'] as Map<String, dynamic>,
            )
          : const NotificationPreferences(),
    );
  }

  Map<String, dynamic> toJson() => {
    'timezone': timezone,
    'date_format': dateFormat,
    'base_currency': baseCurrency,
    'country_of_residence': countryOfResidence,
    'countries_of_banking': countriesOfBanking,
    'notification_preferences': notificationPreferences.toJson(),
  };

  UserSettings copyWith({
    String? timezone,
    String? dateFormat,
    String? baseCurrency,
    String? countryOfResidence,
    List<String>? countriesOfBanking,
    NotificationPreferences? notificationPreferences,
  }) {
    return UserSettings(
      timezone: timezone ?? this.timezone,
      dateFormat: dateFormat ?? this.dateFormat,
      baseCurrency: baseCurrency ?? this.baseCurrency,
      countryOfResidence: countryOfResidence ?? this.countryOfResidence,
      countriesOfBanking: countriesOfBanking ?? this.countriesOfBanking,
      notificationPreferences:
          notificationPreferences ?? this.notificationPreferences,
    );
  }

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is UserSettings &&
          timezone == other.timezone &&
          dateFormat == other.dateFormat &&
          baseCurrency == other.baseCurrency &&
          countryOfResidence == other.countryOfResidence &&
          listEquals(countriesOfBanking, other.countriesOfBanking) &&
          notificationPreferences == other.notificationPreferences;

  @override
  int get hashCode => Object.hash(
    timezone,
    dateFormat,
    baseCurrency,
    countryOfResidence,
    Object.hashAll(countriesOfBanking),
    notificationPreferences,
  );
}
