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

  // Future endpoints:
  // static const String transactions = '/transactions';
  // static const String senders = '/senders';
  // static const String oauth = '/oauth';
  // static const String insights = '/insights';
}
