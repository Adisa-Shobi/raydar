/// Route path constants.
///
/// Adding a new screen:
/// 1. Add a path constant here
/// 2. Add a GoRoute in app_router.dart
/// 3. Create the screen widget in features/
class Routes {
  Routes._();

  static const String splash = '/splash';
  static const String pinSetup = '/pin-setup';
  static const String changePin = '/settings/change-pin';
  static const String home = '/';
  static const String settings = '/settings';
  static const String login = '/login';
  static const String signup = '/signup';
  static const String emailVerification = '/email-verification';
  static const String forgotPassword = '/forgot-password';
  static const String resetPassword = '/reset-password';
  static const String onboarding = '/onboarding';
  static const String onboardingSenders = '/onboarding/senders';
  static const String onboardingPreferences = '/onboarding/preferences';
  static const String onboardingSync = '/onboarding/sync';
  static const String manageSenders = '/settings/senders';
  static const String addSender = '/settings/senders/add';
  static const String templateLibrary = '/settings/senders/templates';
  static const String submitBank = '/settings/senders/submit';
  static const String mySubmissions = '/settings/submissions';
  static const String notificationSettings = '/settings/notifications';
  static const String currencyDisplaySettings = '/settings/currency-display';
  static const String connectedAccounts = '/settings/connected-accounts';
  static const String accountProfile = '/settings/account';
  static const String transactions = '/transactions';
  static const String transactionDetail = '/transactions/:id';
  static const String transactionReview = '/transaction-review';
  static const String deleteAccount = '/settings/account/delete';
  static const String pendingDeletion = '/pending-deletion';
  static const String oauthSuccess = '/oauth/success';
}
