const _sentinel = Object();

class Sender {
  const Sender({
    required this.id,
    required this.userId,
    required this.providerName,
    required this.emailProvider,
    required this.emailPattern,
    required this.isActive,
    this.templateId,
    this.templateVersion,
    required this.createdAt,
    required this.updatedAt,
  });

  final String id;
  final String userId;
  final String providerName;
  final String emailProvider;
  final String emailPattern;
  final bool isActive;
  final String? templateId;
  final int? templateVersion;
  final DateTime createdAt;
  final DateTime updatedAt;

  factory Sender.fromJson(Map<String, dynamic> json) {
    return Sender(
      id: json['id'] as String,
      userId: json['user_id'] as String,
      providerName: json['provider_name'] as String,
      emailProvider: json['email_provider'] as String,
      emailPattern: json['email_pattern'] as String,
      isActive: json['is_active'] as bool,
      templateId: json['template_id'] as String?,
      templateVersion: json['template_version'] as int?,
      createdAt: DateTime.parse(json['created_at'] as String),
      updatedAt: DateTime.parse(json['updated_at'] as String),
    );
  }

  Sender copyWith({
    String? id,
    String? userId,
    String? providerName,
    String? emailProvider,
    String? emailPattern,
    bool? isActive,
    Object? templateId = _sentinel,
    Object? templateVersion = _sentinel,
    DateTime? createdAt,
    DateTime? updatedAt,
  }) {
    return Sender(
      id: id ?? this.id,
      userId: userId ?? this.userId,
      providerName: providerName ?? this.providerName,
      emailProvider: emailProvider ?? this.emailProvider,
      emailPattern: emailPattern ?? this.emailPattern,
      isActive: isActive ?? this.isActive,
      templateId: templateId == _sentinel
          ? this.templateId
          : templateId as String?,
      templateVersion: templateVersion == _sentinel
          ? this.templateVersion
          : templateVersion as int?,
      createdAt: createdAt ?? this.createdAt,
      updatedAt: updatedAt ?? this.updatedAt,
    );
  }
}
