class Transaction {
  const Transaction({
    required this.id,
    required this.category,
    required this.amount,
    required this.originalCurrency,
    required this.confidenceScore,
    required this.transactionDate,
    required this.reviewStatus,
    this.merchantName,
    this.convertedAmount,
    this.convertedCurrency,
    this.currencySymbol,
    this.decimalPlaces = 2,
  });

  static const String unknownMerchant = 'Unknown';

  final String id;
  final String? merchantName;
  final String category;
  final double amount;
  final String originalCurrency;
  final double? convertedAmount;
  final String? convertedCurrency;
  final String? currencySymbol;
  final double confidenceScore;
  final DateTime transactionDate;
  final String reviewStatus;
  final int decimalPlaces;

  /// Returns the best available display symbol for the amount.
  String get displaySymbol =>
      currencySymbol ?? convertedCurrency ?? originalCurrency;

  factory Transaction.fromJson(Map<String, dynamic> json) {
    return Transaction(
      id: json['id'] as String,
      merchantName: json['merchant_name'] as String?,
      category: json['category'] as String,
      amount: (json['amount'] as num).toDouble(),
      originalCurrency: json['original_currency'] as String,
      convertedAmount: (json['converted_amount'] as num?)?.toDouble(),
      convertedCurrency: json['converted_currency'] as String?,
      currencySymbol: json['currency_symbol'] as String?,
      confidenceScore: (json['confidence_score'] as num).toDouble(),
      transactionDate: DateTime.parse(json['transaction_date'] as String),
      reviewStatus: json['review_status'] as String,
      decimalPlaces: json['decimal_places'] as int? ?? 2,
    );
  }
}
