/// Default is the fail-mode value when the SDK is unreachable or the key
/// is missing. Kill-switches should set defaultValue: true.
class Flag {
  const Flag({required this.key, required this.defaultValue});

  final String key;
  final bool defaultValue;

  static const plusPaywall = Flag(
    key: 'enable_plus_paywall',
    defaultValue: false,
  );

  /// Per-row kill-switches for the paywall "What's included" list. Default on
  /// (the aspirational value prop); turn a row off until its feature ships. The
  /// whole list only renders when [plusPaywall] is on.
  static const plusFeatureAi = Flag(
    key: 'enable_plus_feature_ai',
    defaultValue: true,
  );
  static const plusFeatureRecurring = Flag(
    key: 'enable_plus_feature_recurring',
    defaultValue: true,
  );
  static const plusFeatureInsights = Flag(
    key: 'enable_plus_feature_insights',
    defaultValue: true,
  );
  static const plusFeatureCustomCategories = Flag(
    key: 'enable_plus_feature_custom_categories',
    defaultValue: true,
  );
  static const plusFeatureBudgetAlerts = Flag(
    key: 'enable_plus_feature_budget_alerts',
    defaultValue: true,
  );
  static const plusFeatureHousehold = Flag(
    key: 'enable_plus_feature_household',
    defaultValue: true,
  );
  static const plusFeatureNetWorth = Flag(
    key: 'enable_plus_feature_net_worth',
    defaultValue: true,
  );
  static const plusFeatureTaxExport = Flag(
    key: 'enable_plus_feature_tax_export',
    defaultValue: true,
  );

  /// Gates the "submit a new bank" contributor flow + My Submissions entry.
  static const submitNewBank = Flag(
    key: 'enable_submit_new_bank',
    defaultValue: false,
  );

  /// Conversion event bus — master kill-switch + per-trigger gates. All default false.
  static const conversionBus = Flag(
    key: 'enable_conversion_bus',
    defaultValue: false,
  );
  static const conversionTenure = Flag(
    key: 'enable_conversion_tenure',
    defaultValue: false,
  );
}
