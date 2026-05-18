class User {
  const User({
    required this.id,
    required this.email,
    required this.provider,
    required this.emailVerified,
    required this.onboardingComplete,
    required this.notificationTopic,
    this.userHash = '',
  });

  final String id;
  final String email;
  final String provider;
  final bool emailVerified;
  final bool onboardingComplete;
  final String notificationTopic;
  final String userHash;

  factory User.fromJson(Map<String, dynamic> json) {
    return User(
      id: json['id'] as String,
      email: json['email'] as String,
      provider: json['provider'] as String,
      emailVerified: json['email_verified'] as bool,
      onboardingComplete: json['onboarding_complete'] as bool,
      notificationTopic: json['notification_topic'] as String,
      userHash: json['user_hash'] as String? ?? '',
    );
  }

  User copyWith({
    String? id,
    String? email,
    String? provider,
    bool? emailVerified,
    bool? onboardingComplete,
    String? notificationTopic,
    String? userHash,
  }) {
    return User(
      id: id ?? this.id,
      email: email ?? this.email,
      provider: provider ?? this.provider,
      emailVerified: emailVerified ?? this.emailVerified,
      onboardingComplete: onboardingComplete ?? this.onboardingComplete,
      notificationTopic: notificationTopic ?? this.notificationTopic,
      userHash: userHash ?? this.userHash,
    );
  }
}
