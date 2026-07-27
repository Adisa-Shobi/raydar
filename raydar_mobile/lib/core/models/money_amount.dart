import 'package:decimal/decimal.dart';

/// Standard money DTO matching the backend's `money.Amount` — the exact
/// value, its ISO currency, and a pre-formatted display string. Always
/// render [display] as-is; [amount] is there for client-side math only
/// (chart scaling, deltas), never for re-formatting.
class MoneyAmount {
  const MoneyAmount({
    required this.amount,
    required this.currency,
    required this.display,
  });

  final Decimal amount;
  final String currency;
  final String display;

  factory MoneyAmount.fromJson(Map<String, dynamic> json) => MoneyAmount(
    amount: Decimal.parse(json['amount'] as String),
    currency: json['currency'] as String,
    display: json['display'] as String,
  );
}
