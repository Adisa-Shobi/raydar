class SenderTemplate {
  const SenderTemplate({
    required this.id,
    required this.providerName,
    required this.senderEmail,
    required this.version,
    required this.isCurrent,
    this.categoryDefault,
    this.logoUrl,
    required this.regions,
    required this.createdAt,
  });

  final String id;
  final String providerName;
  final String senderEmail;
  final int version;
  final bool isCurrent;
  final String? categoryDefault;
  final String? logoUrl;
  final List<String> regions;
  final DateTime createdAt;

  factory SenderTemplate.fromJson(Map<String, dynamic> json) {
    return SenderTemplate(
      id: json['id'] as String,
      providerName: json['provider_name'] as String,
      senderEmail: json['sender_email'] as String,
      version: json['version'] as int,
      isCurrent: json['is_current'] as bool,
      categoryDefault: json['category_default'] as String?,
      logoUrl: json['logo_url'] as String?,
      regions: (json['regions'] as List<dynamic>?)?.cast<String>() ?? [],
      createdAt: DateTime.parse(json['created_at'] as String),
    );
  }
}
