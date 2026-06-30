import 'package:intl/intl.dart';

/// Shared date/time formatting helpers.

/// Coarse "time ago" string for list timestamps (e.g. "3h ago", "2 days ago").
String relativeTime(DateTime when) {
  final diff = DateTime.now().difference(when);
  if (diff.inMinutes < 1) return 'Just now';
  if (diff.inMinutes < 60) return '${diff.inMinutes}m ago';
  if (diff.inHours < 24) return '${diff.inHours}h ago';
  if (diff.inDays < 7) {
    return '${diff.inDays} day${diff.inDays == 1 ? '' : 's'} ago';
  }
  if (diff.inDays < 30) {
    final w = diff.inDays ~/ 7;
    return '$w week${w == 1 ? '' : 's'} ago';
  }
  final mo = diff.inDays ~/ 30;
  return '$mo month${mo == 1 ? '' : 's'} ago';
}

/// Absolute date+time for an email, e.g. "2 Jun 2025, 09:15".
String formatEmailDate(DateTime when) =>
    DateFormat('d MMM yyyy, HH:mm').format(when);

/// Short calendar date, e.g. "Jun 18, 2026". Used for renewal / trial-end copy.
String formatShortDate(DateTime when) => DateFormat('MMM d, yyyy').format(when);

/// Day-first date for deletion/purge deadlines, e.g. "18 Jun 2026".
String formatPurgeDate(DateTime when) => DateFormat('d MMM yyyy').format(when);

/// Days from now until [when], clamped to [0, 30]. Uses ceiling so a user
/// with 23 h remaining sees 1, not 0.
int daysUntil(DateTime when) {
  final seconds = when.difference(DateTime.now()).inSeconds;
  if (seconds <= 0) return 0;
  return ((seconds + Duration.secondsPerDay - 1) ~/ Duration.secondsPerDay)
      .clamp(0, 30);
}
