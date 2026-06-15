extension StringExtensions on String {
  /// Returns the string with its first character uppercased; empty strings
  /// are returned as-is.
  String get capitalized =>
      isEmpty ? this : '${this[0].toUpperCase()}${substring(1)}';
}
