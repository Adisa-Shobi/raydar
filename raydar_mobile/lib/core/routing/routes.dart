/// Route path constants.
///
/// Settings sub-routes use **relative** segments because they are physically
/// nested under the `/settings` branch in the router tree. Use [SettingsRoutes]
/// when you need the absolute path (e.g. for `context.go`).
///
/// Adding a new screen:
/// 1. Add a path constant here
/// 2. Add a GoRoute in app_router.dart
/// 3. Create the screen widget in features/
class Routes {
  Routes._();

  static const String splash = '/splash';
  static const String welcome = '/welcome';
  static const String pinSetup = '/pin-setup';
  static const String home = '/';
  static const String budget = '/budget';
  static const String settings = '/settings';
  static const String login = '/login';
  static const String signup = '/signup';
  static const String emailVerification = '/email-verification';
  static const String forgotPassword = '/forgot-password';
  static const String resetPassword = '/reset-password';
  static const String onboardingEmail = '/onboarding/email';
  static const String onboardingSenders = '/onboarding/senders';
  static const String onboardingPreferences = '/onboarding/preferences';
  static const String onboardingSync = '/onboarding/sync';
  static const String transactions = '/transactions';
  static const String transactionDetail = '/transactions/:id';
  static const String transactionReview = '/transaction-review';
  // Relative — nested under home. '/transactions/log' would be swallowed by
  // '/transactions/:id'.
  static const String logSpend = 'log-spend';
  static const String logSpendPath = '/log-spend';
  static const String pendingDeletion = '/pending-deletion';
  static const String oauthSuccess = '/oauth/success';

  // Settings sub-routes (relative — nested under /settings in the router tree).
  static const String manageSenders = 'senders';
  static const String discoverSenders = 'discover';
  static const String submitBank = 'senders/submit';
  static const String mySubmissions = 'submissions';
  static const String connectedAccounts = 'connected-accounts';
  static const String accountProfile = 'account';
  static const String deleteAccount = 'delete';
  static const String notificationSettings = 'notifications';
  static const String currencyDisplaySettings = 'currency-display';
  static const String changePin = 'change-pin';
}

/// Absolute paths for settings sub-routes, for use with `context.go()` which
/// requires fully-qualified paths.
class SettingsRoutes {
  SettingsRoutes._();

  static const String manageSenders = '/settings/senders';
  static const String discoverSenders = '/settings/senders/discover';
  static const String submitBank = '/settings/senders/submit';
  static const String mySubmissions = '/settings/submissions';
  static const String connectedAccounts = '/settings/connected-accounts';
  static const String accountProfile = '/settings/account';
  static const String deleteAccount = '/settings/account/delete';
  static const String notificationSettings = '/settings/notifications';
  static const String currencyDisplaySettings = '/settings/currency-display';
  static const String changePin = '/settings/change-pin';
}
