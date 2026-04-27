/// Extracts a fully-formed router path from an FCM data payload. Returns null
/// when the payload does not carry a usable path, in which case taps should
/// be no-ops.
String? resolveNotificationRoute(Map<String, dynamic> data) {
  final raw = data['route'];
  if (raw is! String) return null;
  final path = raw.trim();
  if (path.isEmpty || !path.startsWith('/')) return null;
  return path;
}
