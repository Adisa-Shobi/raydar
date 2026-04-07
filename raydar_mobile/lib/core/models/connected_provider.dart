class ConnectedProvider {
  const ConnectedProvider({required this.provider, required this.email});

  /// The oauthProvider code, e.g. 'google'.
  final String provider;

  /// The email address connected via OAuth.
  final String email;

  factory ConnectedProvider.fromJson(Map<String, dynamic> json) {
    return ConnectedProvider(
      provider: json['provider'] as String,
      email: json['email'] as String,
    );
  }
}
