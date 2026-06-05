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
