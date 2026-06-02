/// Default is the fail-mode value when the SDK is unreachable or the key
/// is missing. Kill-switches should set defaultValue: true.
class Flag {
  const Flag({required this.key, required this.defaultValue});

  final String key;
  final bool defaultValue;

  static const plusPaywall = Flag(
    key: 'enable_plus_paywall',
    defaultValue: false,
  );

  /// Gates the "submit a new bank" contributor flow + My Submissions entry.
  static const submitNewBank = Flag(
    key: 'enable_submit_new_bank',
    defaultValue: false,
  );
}
