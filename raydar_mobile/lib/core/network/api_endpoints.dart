import 'package:raydar_mobile/core/config/app_config.dart';

class ApiEndpoints {
  ApiEndpoints._();

  static const String baseUrl = AppConfig.baseUrl;

  // Auth
  static const String signup = '/auth/signup';
  static const String login = '/auth/login';
  static const String socialLogin = '/auth/login/social';
  static const String logout = '/auth/logout';
  static const String refreshToken = '/auth/refresh';
  static const String verifyEmail = '/auth/verify-email';
  static const String resendVerification = '/auth/resend-verification';
  static const String forgotPassword = '/auth/forgot-password';
  static const String verifyResetPin = '/auth/verify-reset-pin';
  static const String resetPassword = '/auth/reset-password';
  static const String reactivate = '/auth/reactivate';

  // OAuth
  static String oauthConnect(String code) => '/oauth/connect/$code';
  static const String oauthStatus = '/oauth/status';
  static String oauthDisconnect(String code) => '/oauth/disconnect/$code';
  static const String oauthEmailProviders = '/oauth/email-providers';

  // Onboarding
  static const String onboardingComplete = '/user/onboarding-complete';
  static const String onboardingSendersDiscover =
      '/onboarding/senders/discover';

  // Jobs & Scanning
  static const String scan = '/scan';
  static String jobStatus(String id) => '/job/$id';

  // Senders
  static const String senders = '/senders';
  static String sender(String id) => '/senders/$id';
  static const String sendersBulk = '/senders/bulk';
  static const String sendersImport = '/senders/import';

  // Templates
  static const String templates = '/templates';
  static const String templateRegions = '/templates/regions';

  // Template submissions (forward-token bank intake)
  static const String submissionIntents = '/templates/submissions/intents';
  static const String submissionsMine = '/templates/submissions/mine';
  static const String submissionsCoverage = '/templates/submissions/coverage';
  static String submission(String id) => '/templates/submissions/$id';
  static String submissionConfirm(String id) =>
      '/templates/submissions/$id/confirm';

  // Settings
  static const String userSettings = '/user/settings';

  // Currencies
  static const String currencies = '/currencies';

  // Dashboard
  static const String dashboardOverview = '/dashboard/overview';

  // Budget
  static const String budgetOverview = '/budget/overview';

  // Transactions
  static const String transactions = '/transactions';
  static const String transactionSearch = '/transactions/search';
  static const String transactionCategories = '/transaction-categories';
  static const String transactionReviewList =
      '/transactions/transaction-review';
  static String transaction(String id) => '/transactions/$id';
  static String transactionReview(String id) => '/transactions/$id/review';

  // Billing
  static const String billingEntitlements = '/billing/entitlements';

  // Account
  static const String requestDeletionCode = '/user/deletion/request-code';
  static const String deleteAccount = '/user';
}
