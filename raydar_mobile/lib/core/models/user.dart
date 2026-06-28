class User {
  const User({
    required this.id,
    this.name,
    required this.email,
    required this.provider,
    required this.emailVerified,
    required this.onboardingComplete,
    required this.notificationTopic,
    this.hasPassword = false,
    this.userHash = '',
    this.countryOfResidence = '',
    this.countriesOfBanking = const [],
    this.createdAt,
  });

  final String id;
  final String? name;
  final String email;
  final String provider;
  final bool emailVerified;
  final bool onboardingComplete;
  final bool hasPassword;
  final String notificationTopic;
  final String userHash;
  final String countryOfResidence;
  final List<String> countriesOfBanking;
  final DateTime? createdAt;

  factory User.fromJson(Map<String, dynamic> json) {
    final banking = json['countries_of_banking'];
    return User(
      id: json['id'] as String,
      name: json['name'] as String?,
      email: json['email'] as String,
      provider: json['provider'] as String,
      emailVerified: json['email_verified'] as bool,
      onboardingComplete: json['onboarding_complete'] as bool,
      hasPassword: json['has_password'] as bool? ?? false,
      notificationTopic: json['notification_topic'] as String,
      userHash: json['user_hash'] as String? ?? '',
      countryOfResidence: json['country_of_residence'] as String? ?? '',
      countriesOfBanking: banking is List
          ? List<String>.unmodifiable(banking.cast<String>())
          : const [],
      createdAt: DateTime.tryParse(json['created_at'] as String? ?? ''),
    );
  }

  User copyWith({
    String? id,
    String? name,
    String? email,
    String? provider,
    bool? emailVerified,
    bool? onboardingComplete,
    bool? hasPassword,
    String? notificationTopic,
    String? userHash,
    String? countryOfResidence,
    List<String>? countriesOfBanking,
    DateTime? createdAt,
  }) {
    return User(
      id: id ?? this.id,
      name: name ?? this.name,
      email: email ?? this.email,
      provider: provider ?? this.provider,
      emailVerified: emailVerified ?? this.emailVerified,
      onboardingComplete: onboardingComplete ?? this.onboardingComplete,
      hasPassword: hasPassword ?? this.hasPassword,
      notificationTopic: notificationTopic ?? this.notificationTopic,
      userHash: userHash ?? this.userHash,
      countryOfResidence: countryOfResidence ?? this.countryOfResidence,
      countriesOfBanking: countriesOfBanking ?? this.countriesOfBanking,
      createdAt: createdAt ?? this.createdAt,
    );
  }
}
