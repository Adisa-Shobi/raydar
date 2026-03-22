class User {
  const User({
    required this.id,
    required this.email,
    required this.provider,
    required this.emailVerified,
    required this.notificationTopic,
  });

  final String id;
  final String email;
  final String provider;
  final bool emailVerified;
  final String notificationTopic;

  factory User.fromJson(Map<String, dynamic> json) {
    return User(
      id: json['id'] as String,
      email: json['email'] as String,
      provider: json['provider'] as String,
      emailVerified: json['email_verified'] as bool,
      notificationTopic: json['notification_topic'] as String,
    );
  }
}
