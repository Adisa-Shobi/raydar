import 'package:raydar_mobile/core/models/transaction.dart';

class TransactionPage {
  const TransactionPage({
    required this.transactions,
    required this.hasMore,
    required this.limit,
    required this.total,
    this.cursor,
  });

  final List<Transaction> transactions;
  final String? cursor;
  final bool hasMore;
  final int limit;
  final int total;

  factory TransactionPage.fromJson(Map<String, dynamic> json) {
    final pagination = json['pagination'] as Map<String, dynamic>;
    return TransactionPage(
      transactions: (json['transactions'] as List<dynamic>)
          .map((e) => Transaction.fromJson(e as Map<String, dynamic>))
          .toList(),
      cursor: pagination['cursor'] as String?,
      hasMore: pagination['has_more'] as bool,
      limit: pagination['limit'] as int,
      total: pagination['total'] as int,
    );
  }
}
