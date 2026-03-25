import 'package:raydar_mobile/core/models/models.dart';

enum CurrencyDisplayStatus { initial, loading, loaded, saving, saved, failure }

class CurrencyDisplayState {
  const CurrencyDisplayState({
    this.status = CurrencyDisplayStatus.initial,
    this.currencies = const [],
    this.originalCurrency = 'USD',
    this.originalDateFormat = 'yyyy-MM-dd',
    this.originalTimezone = 'UTC',
    this.baseCurrency = 'USD',
    this.dateFormat = 'yyyy-MM-dd',
    this.timezone = 'UTC',
    this.timezoneQuery = '',
    this.errorMessage,
  });

  final CurrencyDisplayStatus status;
  final List<Currency> currencies;
  final String originalCurrency;
  final String originalDateFormat;
  final String originalTimezone;
  final String baseCurrency;
  final String dateFormat;
  final String timezone;
  final String timezoneQuery;
  final String? errorMessage;

  bool get hasChanges =>
      baseCurrency != originalCurrency ||
      dateFormat != originalDateFormat ||
      timezone != originalTimezone;

  bool get isLoaded =>
      status == CurrencyDisplayStatus.loaded ||
      status == CurrencyDisplayStatus.saving ||
      status == CurrencyDisplayStatus.saved;

  CurrencyDisplayState copyWith({
    CurrencyDisplayStatus? status,
    List<Currency>? currencies,
    String? originalCurrency,
    String? originalDateFormat,
    String? originalTimezone,
    String? baseCurrency,
    String? dateFormat,
    String? timezone,
    String? timezoneQuery,
    String? errorMessage,
  }) {
    return CurrencyDisplayState(
      status: status ?? this.status,
      currencies: currencies ?? this.currencies,
      originalCurrency: originalCurrency ?? this.originalCurrency,
      originalDateFormat: originalDateFormat ?? this.originalDateFormat,
      originalTimezone: originalTimezone ?? this.originalTimezone,
      baseCurrency: baseCurrency ?? this.baseCurrency,
      dateFormat: dateFormat ?? this.dateFormat,
      timezone: timezone ?? this.timezone,
      timezoneQuery: timezoneQuery ?? this.timezoneQuery,
      errorMessage: errorMessage,
    );
  }
}
