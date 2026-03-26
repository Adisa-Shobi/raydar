class TransactionCategory {
  const TransactionCategory({required this.id, required this.name});

  final String id;
  final String name;

  factory TransactionCategory.fromJson(Map<String, dynamic> json) {
    return TransactionCategory(
      id: json['id'] as String,
      name: json['name'] as String,
    );
  }
}
