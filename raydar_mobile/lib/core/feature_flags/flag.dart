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

  /// Per-feature Plus flags. Default false (fail-closed); dark until enabled in GrowthBook.
  /// Dual-duty: gates the backend endpoint AND drives the paywall feature list.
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

  /// Dark-launch gate for the whole Budget feature.
  static const budget = Flag(key: 'enable_budget', defaultValue: false);

  /// Conversion event bus — master kill-switch + per-trigger gates. All default false.
  static const conversionBus = Flag(
    key: 'enable_conversion_bus',
    defaultValue: false,
  );
  static const conversionTenure = Flag(
    key: 'enable_conversion_tenure',
    defaultValue: false,
  );
  static const conversionTrialEnding = Flag(
    key: 'enable_conversion_trial_ending',
    defaultValue: false,
  );
  static const robustCurrencyHeuristic = Flag(
    key: 'enable_robust_currency_heuristic',
    defaultValue: false,
  );

  /// Enforcement toggle, not a dark-launch gate: off means the backend is
  /// still ingesting for lapsed trials, so the frozen-ledger UI should stay
  /// hidden even after `trial_ends_at` has passed — showing it while
  /// enforcement is off would tell the user their mail stopped syncing when
  /// it hasn't.
  static const enforceTrialGate = Flag(
    key: 'enforce_trial_ingestion_gate',
    defaultValue: false,
  );
}
