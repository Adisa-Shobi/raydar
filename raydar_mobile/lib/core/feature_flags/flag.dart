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

  /// Per-feature Plus flags. Default false (fail-closed): a feature is dark until
  /// explicitly enabled in GrowthBook. These flags serve dual duty — they gate the
  /// backend endpoint and drive the paywall's "What's included" list. A feature is
  /// advertised and reachable only once its flag is turned on.
  static const plusFeatureAi = Flag(
    key: 'enable_plus_feature_ai',
    defaultValue: false,
  );
  static const plusFeatureRecurring = Flag(
    key: 'enable_plus_feature_recurring',
    defaultValue: false,
  );
  static const plusFeatureInsights = Flag(
    key: 'enable_plus_feature_insights',
    defaultValue: false,
  );
  static const plusFeatureCustomCategories = Flag(
    key: 'enable_plus_feature_custom_categories',
    defaultValue: false,
  );
  static const plusFeatureBudgetAlerts = Flag(
    key: 'enable_plus_feature_budget_alerts',
    defaultValue: false,
  );
  static const plusFeatureHousehold = Flag(
    key: 'enable_plus_feature_household',
    defaultValue: false,
  );
  static const plusFeatureNetWorth = Flag(
    key: 'enable_plus_feature_net_worth',
    defaultValue: false,
  );
  static const plusFeatureTaxExport = Flag(
    key: 'enable_plus_feature_tax_export',
    defaultValue: false,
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
