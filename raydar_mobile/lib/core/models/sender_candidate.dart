/// One address surfaced by sender discovery: who emails this user, ranked by
/// frequency. Not a claim about what the email is about — discovery reads
/// only From headers, never content.
class SenderCandidate {
  const SenderCandidate({
    required this.displayName,
    required this.email,
    required this.count,
    this.templateId,
  });

  final String displayName;
  final String email;
  final int count;

  /// Set when [email] matches a known parsing template, so the picker can
  /// flag it "covered" and import it template-backed.
  final String? templateId;

  bool get isCovered => templateId != null;

  factory SenderCandidate.fromJson(Map<String, dynamic> json) {
    return SenderCandidate(
      displayName: json['display_name'] as String,
      email: json['email'] as String,
      count: json['count'] as int,
      templateId: json['template_id'] as String?,
    );
  }

  Map<String, dynamic> toJson() => {
    'display_name': displayName,
    'email': email,
    'count': count,
    'template_id': templateId,
  };
}
