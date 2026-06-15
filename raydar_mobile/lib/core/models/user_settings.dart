import 'package:flutter/foundation.dart';

// Category keys mirror domain/notification.go constants and must stay in sync.
const _kLargeTransaction = 'large_transaction';
const _kMonthlySpending = 'monthly_spending';
const _kWeeklyBrief = 'weekly_brief';
const _kReviewNeeded = 'review_needed';
const _kSubmissionReviewed = 'submission_reviewed';

/// Per-category delivery channel switches.
/// `inApp` is always-on server-side (the notifications row IS the in-app
/// delivery), so the mobile UI only exposes `push` and `email`.
class ChannelPrefs {
  const ChannelPrefs({
    this.push = false,
    this.email = false,
    this.inApp = true,
  });

  final bool push;
  final bool email;
  final bool inApp;

  factory ChannelPrefs.fromJson(Map<String, dynamic> json) => ChannelPrefs(
    push: json['push'] as bool? ?? false,
    email: json['email'] as bool? ?? false,
    inApp: json['in_app'] as bool? ?? true,
  );

  Map<String, dynamic> toJson() => {
    'push': push,
    'email': email,
    'in_app': inApp,
  };

  ChannelPrefs copyWith({bool? push, bool? email, bool? inApp}) => ChannelPrefs(
    push: push ?? this.push,
    email: email ?? this.email,
    inApp: inApp ?? this.inApp,
  );

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is ChannelPrefs &&
          push == other.push &&
          email == other.email &&
          inApp == other.inApp;

  @override
  int get hashCode => Object.hash(push, email, inApp);
}

class NotificationThresholds {
  const NotificationThresholds({
    this.largeTransactionThreshold = 100,
    this.monthlySpendingLimit = 0,
  });

  final double largeTransactionThreshold;
  final double monthlySpendingLimit;

  factory NotificationThresholds.fromJson(Map<String, dynamic> json) =>
      NotificationThresholds(
        largeTransactionThreshold:
            (json['large_transaction_threshold'] as num?)?.toDouble() ?? 100,
        monthlySpendingLimit:
            (json['monthly_spending_limit'] as num?)?.toDouble() ?? 0,
      );

  Map<String, dynamic> toJson() => {
    'large_transaction_threshold': largeTransactionThreshold,
    'monthly_spending_limit': monthlySpendingLimit,
  };

  NotificationThresholds copyWith({
    double? largeTransactionThreshold,
    double? monthlySpendingLimit,
  }) => NotificationThresholds(
    largeTransactionThreshold:
        largeTransactionThreshold ?? this.largeTransactionThreshold,
    monthlySpendingLimit: monthlySpendingLimit ?? this.monthlySpendingLimit,
  );

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is NotificationThresholds &&
          largeTransactionThreshold == other.largeTransactionThreshold &&
          monthlySpendingLimit == other.monthlySpendingLimit;

  @override
  int get hashCode =>
      Object.hash(largeTransactionThreshold, monthlySpendingLimit);
}

/// Category × channel notification preference matrix, matching the backend's
/// `domain.NotificationPreferences` JSON shape:
/// `{ "channels": { "<category>": { push, email, in_app } }, "thresholds": { … } }`.
///
/// The mobile UI shows simplified per-category on/off toggles that control
/// push+email for that category (in_app is always-on server-side).
class NotificationPreferences {
  const NotificationPreferences({
    this.channels = const {},
    this.thresholds = const NotificationThresholds(),
  });

  final Map<String, ChannelPrefs> channels;
  final NotificationThresholds thresholds;

  // ── UI convenience getters (push channel = primary mobile signal) ──────────

  bool get weeklyBrief => channels[_kWeeklyBrief]?.push ?? false;
  // spendingAlerts controls both large_transaction and monthly_spending.
  bool get spendingAlerts => channels[_kLargeTransaction]?.push ?? true;
  bool get reviewNeeded => channels[_kReviewNeeded]?.push ?? false;
  bool get submissionReviewed => channels[_kSubmissionReviewed]?.push ?? true;
  double get largeTransactionThreshold => thresholds.largeTransactionThreshold;
  double get monthlySpendingLimit => thresholds.monthlySpendingLimit;

  // ── Toggle helpers (used by NotificationSettingsCubit) ────────────────────

  NotificationPreferences withWeeklyBriefToggled() =>
      _setEnabled(_kWeeklyBrief, !weeklyBrief);

  NotificationPreferences withSpendingAlertsToggled() {
    final next = !spendingAlerts;
    return _setEnabled(
      _kLargeTransaction,
      next,
    )._setEnabled(_kMonthlySpending, next);
  }

  NotificationPreferences withReviewNeededToggled() =>
      _setEnabled(_kReviewNeeded, !reviewNeeded);

  NotificationPreferences withSubmissionReviewedToggled() =>
      _setEnabled(_kSubmissionReviewed, !submissionReviewed);

  NotificationPreferences withLargeTransactionThreshold(double value) =>
      copyWith(
        thresholds: thresholds.copyWith(largeTransactionThreshold: value),
      );

  NotificationPreferences withMonthlySpendingLimit(double value) =>
      copyWith(thresholds: thresholds.copyWith(monthlySpendingLimit: value));

  // ── Serialisation ─────────────────────────────────────────────────────────

  factory NotificationPreferences.fromJson(Map<String, dynamic> json) {
    final rawChannels = json['channels'];
    final rawThresholds = json['thresholds'];
    final channelMap = <String, ChannelPrefs>{};
    if (rawChannels is Map) {
      rawChannels.forEach((key, value) {
        if (value is Map<String, dynamic>) {
          channelMap['$key'] = ChannelPrefs.fromJson(value);
        }
      });
    }
    return NotificationPreferences(
      channels: channelMap,
      thresholds: rawThresholds is Map<String, dynamic>
          ? NotificationThresholds.fromJson(rawThresholds)
          : const NotificationThresholds(),
    );
  }

  Map<String, dynamic> toJson() => {
    'channels': channels.map((k, v) => MapEntry(k, v.toJson())),
    'thresholds': thresholds.toJson(),
  };

  // ── Equality & hashing ────────────────────────────────────────────────────

  NotificationPreferences copyWith({
    Map<String, ChannelPrefs>? channels,
    NotificationThresholds? thresholds,
  }) => NotificationPreferences(
    channels: channels ?? this.channels,
    thresholds: thresholds ?? this.thresholds,
  );

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is NotificationPreferences &&
          mapEquals(channels, other.channels) &&
          thresholds == other.thresholds;

  @override
  int get hashCode {
    // Sort keys so map ordering doesn't affect hash stability.
    final sorted = channels.entries.toList()
      ..sort((a, b) => a.key.compareTo(b.key));
    return Object.hash(
      Object.hashAll(sorted.map((e) => Object.hash(e.key, e.value))),
      thresholds,
    );
  }

  // ── Private helpers ───────────────────────────────────────────────────────

  /// Sets push+email for [key] to [enabled]; leaves in_app unchanged.
  NotificationPreferences _setEnabled(String key, bool enabled) {
    final current = channels[key] ?? const ChannelPrefs();
    return copyWith(
      channels: {
        ...channels,
        key: current.copyWith(push: enabled, email: enabled),
      },
    );
  }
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
