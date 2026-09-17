class StorageKeys {
  StorageKeys._();

  static const String accessToken = 'access_token';
  static const String refreshToken = 'refresh_token';
  static const String userId = 'user_id';
  static const String userName = 'user_name';
  static const String userEmail = 'user_email';
  static const String userProvider = 'user_provider';
  static const String emailVerified = 'email_verified';
  static const String notificationTopic = 'notification_topic';
  static const String onboardingComplete = 'onboarding_complete';
  static const String hasSeenWelcome = 'has_seen_welcome';
  static const String hasSeenFirstTransaction = 'has_seen_first_transaction';
  static const String hasPassword = 'has_password';
  static const String userCreatedAt = 'user_created_at';
  static const String pinData = 'pin_data';
  static const String biometricEnabled = 'biometric_enabled';
  static const String pinAttemptCount = 'pin_attempt_count';
  static const String pinLockoutUntil = 'pin_lockout_until';

  /// Every secure-storage key. Keep in sync when adding one — the keychain
  /// accessibility migration in SecureStorageService walks this list, and a
  /// key missing from it keeps its old accessibility, which silently breaks
  /// the delete queries that carry the new one.
  static const List<String> all = [
    accessToken,
    refreshToken,
    userId,
    userName,
    userEmail,
    userProvider,
    emailVerified,
    notificationTopic,
    onboardingComplete,
    hasSeenWelcome,
    hasSeenFirstTransaction,
    hasPassword,
    userCreatedAt,
    pinData,
    biometricEnabled,
    pinAttemptCount,
    pinLockoutUntil,
  ];
}
