/// Formats a lockout countdown as a compact human string: `45s`, `5m`,
/// `5m 30s`, `1h`, `1h 2m`.
String formatLockoutRemaining(Duration remaining) {
  final secs = remaining.inSeconds;
  if (secs < 60) return '${secs}s';
  final mins = remaining.inMinutes;
  if (mins < 60) {
    final s = secs % 60;
    return s == 0 ? '${mins}m' : '${mins}m ${s}s';
  }
  final hours = remaining.inHours;
  final m = mins % 60;
  return m == 0 ? '${hours}h' : '${hours}h ${m}m';
}
