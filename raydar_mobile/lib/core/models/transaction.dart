import 'package:decimal/decimal.dart';

/// Sentinel for nullable copyWith fields.
const _sentinel = Object();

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
    this.rawMerchantName,
    this.description,
    this.paymentMethod,
    this.transactionType,
    this.isRecurring,
    this.parsingMethod,
    this.subcategory,
    this.exchangeRate,
    this.convertedAmount,
    this.convertedCurrency,
    this.convertedSymbol,
    this.convertedDecimalPlaces,
    this.currencySymbol,
    this.decimalPlaces = 2,
  });

  static const String unknownMerchant = 'Unknown';

  final String id;
  final String? merchantName;
  final String? rawMerchantName;
  final String category;
  final Decimal amount;
  final String originalCurrency;
  final Decimal? convertedAmount;
  final String? convertedCurrency;
  final String? convertedSymbol;
  final int? convertedDecimalPlaces;
  final String? currencySymbol;
  final double? exchangeRate;
  final double confidenceScore;
  final DateTime transactionDate;
  final String reviewStatus;
  final int decimalPlaces;
  final String? description;
  final String? paymentMethod;
  final String? transactionType;
  final bool? isRecurring;
  final String? parsingMethod;
  final String? subcategory;

  /// Returns the best available display symbol for the amount actually shown
  /// (the converted amount when present, otherwise the original amount).
  String get displaySymbol => convertedAmount != null
      ? (convertedSymbol ?? convertedCurrency ?? originalCurrency)
      : (currencySymbol ?? originalCurrency);

  /// Returns the decimal places matching [displaySymbol]'s amount.
  int get displayDecimalPlaces => convertedAmount != null
      ? (convertedDecimalPlaces ?? decimalPlaces)
      : decimalPlaces;

  /// Whether the transaction involves a currency conversion.
  bool get isMultiCurrency =>
      convertedCurrency != null && convertedCurrency != originalCurrency;

  factory Transaction.fromJson(Map<String, dynamic> json) {
    return Transaction(
      id: json['id'] as String,
      merchantName: json['merchant_name'] as String?,
      rawMerchantName: json['raw_merchant_name'] as String?,
      category: json['category'] as String,
      amount: Decimal.parse(json['amount'] as String),
      originalCurrency: json['original_currency'] as String,
      convertedAmount: json['converted_amount'] != null
          ? Decimal.parse(json['converted_amount'] as String)
          : null,
      convertedCurrency: json['converted_currency'] as String?,
      convertedSymbol: json['converted_symbol'] as String?,
      convertedDecimalPlaces: json['converted_decimal_places'] as int?,
      currencySymbol: json['currency_symbol'] as String?,
      exchangeRate: (json['exchange_rate'] as num?)?.toDouble(),
      confidenceScore: (json['confidence_score'] as num).toDouble(),
      transactionDate: DateTime.parse(json['transaction_date'] as String),
      reviewStatus: json['review_status'] as String,
      decimalPlaces: json['decimal_places'] as int? ?? 2,
      description: json['description'] as String?,
      paymentMethod: json['payment_method'] as String?,
      transactionType: json['transaction_type'] as String?,
      isRecurring: json['is_recurring'] as bool?,
      parsingMethod: json['parsing_method'] as String?,
      subcategory: json['subcategory'] as String?,
    );
  }

  Transaction copyWith({
    String? id,
    String? category,
    Decimal? amount,
    String? originalCurrency,
    double? confidenceScore,
    DateTime? transactionDate,
    String? reviewStatus,
    int? decimalPlaces,
    Object? merchantName = _sentinel,
    Object? rawMerchantName = _sentinel,
    Object? description = _sentinel,
    Object? paymentMethod = _sentinel,
    Object? transactionType = _sentinel,
    Object? isRecurring = _sentinel,
    Object? parsingMethod = _sentinel,
    Object? subcategory = _sentinel,
    Object? exchangeRate = _sentinel,
    Object? convertedAmount = _sentinel,
    Object? convertedCurrency = _sentinel,
    Object? convertedSymbol = _sentinel,
    Object? convertedDecimalPlaces = _sentinel,
    Object? currencySymbol = _sentinel,
  }) {
    return Transaction(
      id: id ?? this.id,
      category: category ?? this.category,
      amount: amount ?? this.amount,
      originalCurrency: originalCurrency ?? this.originalCurrency,
      confidenceScore: confidenceScore ?? this.confidenceScore,
      transactionDate: transactionDate ?? this.transactionDate,
      reviewStatus: reviewStatus ?? this.reviewStatus,
      decimalPlaces: decimalPlaces ?? this.decimalPlaces,
      merchantName: merchantName == _sentinel
          ? this.merchantName
          : merchantName as String?,
      rawMerchantName: rawMerchantName == _sentinel
          ? this.rawMerchantName
          : rawMerchantName as String?,
      description: description == _sentinel
          ? this.description
          : description as String?,
      paymentMethod: paymentMethod == _sentinel
          ? this.paymentMethod
          : paymentMethod as String?,
      transactionType: transactionType == _sentinel
          ? this.transactionType
          : transactionType as String?,
      isRecurring: isRecurring == _sentinel
          ? this.isRecurring
          : isRecurring as bool?,
      parsingMethod: parsingMethod == _sentinel
          ? this.parsingMethod
          : parsingMethod as String?,
      subcategory: subcategory == _sentinel
          ? this.subcategory
          : subcategory as String?,
      exchangeRate: exchangeRate == _sentinel
          ? this.exchangeRate
          : exchangeRate as double?,
      convertedAmount: convertedAmount == _sentinel
          ? this.convertedAmount
          : convertedAmount as Decimal?,
      convertedCurrency: convertedCurrency == _sentinel
          ? this.convertedCurrency
          : convertedCurrency as String?,
      convertedSymbol: convertedSymbol == _sentinel
          ? this.convertedSymbol
          : convertedSymbol as String?,
      convertedDecimalPlaces: convertedDecimalPlaces == _sentinel
          ? this.convertedDecimalPlaces
          : convertedDecimalPlaces as int?,
      currencySymbol: currencySymbol == _sentinel
          ? this.currencySymbol
          : currencySymbol as String?,
    );
  }
}
