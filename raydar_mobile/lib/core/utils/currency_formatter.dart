import 'package:decimal/decimal.dart';
import 'package:decimal/intl.dart';
import 'package:intl/intl.dart';

/// Returns the display symbol for an ISO 4217 [currencyCode].
/// Falls back to the code itself if the symbol cannot be resolved
/// (e.g. "USD" → "$", unknown code → the code string).
String currencySymbolFor(String currencyCode) =>
    NumberFormat.simpleCurrency(name: currencyCode).currencySymbol;

/// Formats a monetary amount.
///
/// Provide either [symbol] (e.g. "$") or [currencyCode] (e.g. "USD") —
/// if [symbol] is omitted the symbol is resolved from [currencyCode].
/// Returns e.g. "$1,245.67" or "KSh82.10".
///
/// Uses `DecimalFormatter` (package:decimal/intl.dart) so `NumberFormat`
/// operates on [amount] via rational arithmetic instead of `double` —
/// full precision, locale-aware grouping/decimal separators for free.
String formatCurrency(
  Decimal amount, {
  String? symbol,
  String? currencyCode,
  int decimalDigits = 2,
}) {
  assert(
    symbol != null || currencyCode != null,
    'Provide either symbol or currencyCode',
  );
  final resolvedSymbol = symbol ?? currencySymbolFor(currencyCode!);
  final format = NumberFormat.currency(
    symbol: resolvedSymbol,
    decimalDigits: decimalDigits,
  );
  return DecimalFormatter(format).format(amount);
}
