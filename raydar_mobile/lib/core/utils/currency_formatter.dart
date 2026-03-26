import 'package:intl/intl.dart';

/// Formats a monetary amount with the given currency symbol.
/// Returns e.g. "$1,245.67" or "KSh82.10".
String formatCurrency(
  double amount, {
  required String symbol,
  int decimalDigits = 2,
}) {
  return NumberFormat.currency(
    symbol: symbol,
    decimalDigits: decimalDigits,
  ).format(amount);
}
