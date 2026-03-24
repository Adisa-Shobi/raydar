class ApiEndpoints {
  ApiEndpoints._();

  static const String baseUrl = 'https://stash-buhi.onrender.com/api/v1';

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

  // OAuth
  static String oauthConnect(String code) => '/oauth/connect/$code';
  static const String oauthStatus = '/oauth/status';
  static const String oauthEmailProviders = '/oauth/email-providers';

  // Onboarding
  static const String onboardingComplete = '/user/onboarding-complete';
}
