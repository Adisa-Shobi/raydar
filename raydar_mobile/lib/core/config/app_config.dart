class AppConfig {
  AppConfig._();

  static const String baseUrl = String.fromEnvironment(
    'BASE_URL',
    defaultValue: 'https://stash-buhi.onrender.com/api/v1',
  );

  static const String googleIosClientId = String.fromEnvironment(
    'GOOGLE_IOS_CLIENT_ID',
  );

  static const String googleServerClientId = String.fromEnvironment(
    'GOOGLE_SERVER_CLIENT_ID',
  );

  static const String termsUrl = String.fromEnvironment('TERMS_URL');

  static const String privacyUrl = String.fromEnvironment('PRIVACY_URL');

  static const String supportUrl = String.fromEnvironment('SUPPORT_URL');

  static const String growthbookApiHost = String.fromEnvironment(
    'GROWTHBOOK_API_HOST',
    defaultValue: 'https://cdn.growthbook.io',
  );

  static const String growthbookClientKey = String.fromEnvironment(
    'GROWTHBOOK_CLIENT_KEY',
  );

  static const String featureFlagsOverride = String.fromEnvironment(
    'FEATURE_FLAGS_OVERRIDE',
  );

  // RevenueCat public SDK keys — safe to ship in the binary, injected per build.
  static const String revenueCatIosApiKey = String.fromEnvironment(
    'REVENUECAT_IOS_API_KEY',
  );

  static const String revenueCatAndroidApiKey = String.fromEnvironment(
    'REVENUECAT_ANDROID_API_KEY',
  );

  // RevenueCat offering lookup key (e.g. "prod"). Empty ⇒ dashboard current.
  static const String revenueCatOfferingId = String.fromEnvironment(
    'REVENUECAT_OFFERING_ID',
  );
}
