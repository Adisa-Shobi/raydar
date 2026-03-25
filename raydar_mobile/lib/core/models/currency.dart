class Currency {
  const Currency({
    required this.code,
    required this.name,
    required this.symbol,
    required this.decimalPlaces,
  });

  final String code;
  final String name;
  final String symbol;
  final int decimalPlaces;

  factory Currency.fromJson(Map<String, dynamic> json) {
    return Currency(
      code: json['code'] as String,
      name: json['name'] as String,
      symbol: json['symbol'] as String,
      decimalPlaces: json['decimal_places'] as int,
    );
  }

  /// Display label for selection sheets, e.g. "$ USD — US Dollar"
  String get displayLabel => '$symbol $code — $name';
}
