/// Extracts up to two initials from a name or email string.
///
/// For names: splits on spaces → "John Doe" → "JD"
/// For emails: splits the local part on `.`, `_`, `-`, `+` → "john.doe@x.com" → "JD"
/// Falls back to the first two characters if no separators are found.
String extractInitials(String value) {
  if (value.isEmpty) return '?';

  // If it looks like an email, use the local part.
  final source = value.contains('@') ? value.split('@').first : value;

  final parts = source.split(RegExp(r'[\s._\-+]'));
  if (parts.length >= 2 && parts[0].isNotEmpty && parts[1].isNotEmpty) {
    return '${parts[0][0]}${parts[1][0]}'.toUpperCase();
  }
  return source.substring(0, source.length.clamp(0, 2)).toUpperCase();
}
