class EmailProvider {
  const EmailProvider({
    required this.code,
    required this.name,
    required this.logoUrl,
    required this.available,
    this.oauthProvider,
  });

  final String code;
  final String name;
  final String logoUrl;
  final bool available;
  final String? oauthProvider;

  factory EmailProvider.fromJson(Map<String, dynamic> json) {
    return EmailProvider(
      code: json['code'] as String,
      name: json['name'] as String,
      logoUrl: json['logo_url'] as String,
      available: json['available'] as bool,
      oauthProvider: json['oauth_provider'] as String?,
    );
  }
}
