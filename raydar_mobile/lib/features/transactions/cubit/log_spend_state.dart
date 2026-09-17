import 'package:decimal/decimal.dart';
import 'package:raydar_mobile/core/models/models.dart';

enum LogSpendStatus { idle, submitting, success, failure }

/// The two directions a user can log by hand. `reversal` is parser-derived and
/// deliberately absent.
enum SpendDirection {
  debit('debit'),
  credit('credit');

  const SpendDirection(this.wireValue);

  final String wireValue;

  bool get isCredit => this == SpendDirection.credit;
}

class LogSpendState {
  const LogSpendState({
    required this.currency,
    required this.currencySymbol,
    required this.occurredAt,
    this.status = LogSpendStatus.idle,
    this.direction = SpendDirection.debit,
    this.amount = '',
    this.category = defaultCategory,
    this.merchant = '',
    this.categories = const [],
    this.currencies = const [],
    this.errorMessage,
  });

  /// What the backend falls back to for an unrecognised name, surfaced up front
  /// so the field is never empty.
  static const String defaultCategory = 'Other';

  final LogSpendStatus status;
  final SpendDirection direction;
  final String amount;
  final String category;
  final String merchant;
  final String currency;
  final String currencySymbol;
  final DateTime occurredAt;
  final List<TransactionCategory> categories;
  final List<Currency> currencies;
  final String? errorMessage;

  /// The amount the field currently holds, or null if it isn't a number yet.
  ///
  /// The submit path posts this exact value — parsing here rather than again
  /// at submit keeps a string the button accepts ("5.") from throwing later.
  Decimal? get parsedAmount {
    final parsed = Decimal.tryParse(amount);
    return parsed != null && parsed > Decimal.zero ? parsed : null;
  }

  bool get isValid => parsedAmount != null;

  LogSpendState copyWith({
    LogSpendStatus? status,
    SpendDirection? direction,
    String? amount,
    String? category,
    String? merchant,
    String? currency,
    String? currencySymbol,
    DateTime? occurredAt,
    List<TransactionCategory>? categories,
    List<Currency>? currencies,
    String? errorMessage,
  }) {
    return LogSpendState(
      status: status ?? this.status,
      direction: direction ?? this.direction,
      amount: amount ?? this.amount,
      category: category ?? this.category,
      merchant: merchant ?? this.merchant,
      currency: currency ?? this.currency,
      currencySymbol: currencySymbol ?? this.currencySymbol,
      occurredAt: occurredAt ?? this.occurredAt,
      categories: categories ?? this.categories,
      currencies: currencies ?? this.currencies,
      errorMessage: errorMessage,
    );
  }
}
