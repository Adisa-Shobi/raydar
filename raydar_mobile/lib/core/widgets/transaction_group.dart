import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:intl/intl.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/section_label.dart';
import 'package:raydar_mobile/core/widgets/transaction_tile.dart';

class TransactionGroup extends StatelessWidget {
  const TransactionGroup({
    required this.label,
    required this.transactions,
    this.onTransactionTap,
    super.key,
  });

  final String label;
  final List<Transaction> transactions;
  final void Function(Transaction)? onTransactionTap;

  /// Groups a flat list of transactions by relative date labels.
  static List<TransactionGroup> groupByDate(
    List<Transaction> transactions, {
    void Function(Transaction)? onTransactionTap,
  }) {
    if (transactions.isEmpty) return [];

    final now = DateTime.now();
    final today = DateTime(now.year, now.month, now.day);
    final yesterday = today.subtract(const Duration(days: 1));
    final dateFormat = DateFormat('MMM d');

    final groups = <String, List<Transaction>>{};
    final groupOrder = <String>[];

    for (final txn in transactions) {
      final localDate = txn.transactionDate.toLocal();
      final txnDate = DateTime(localDate.year, localDate.month, localDate.day);

      String label;
      if (txnDate == today) {
        label = 'TODAY';
      } else if (txnDate == yesterday) {
        label = 'YESTERDAY';
      } else {
        label = dateFormat.format(localDate).toUpperCase();
      }

      if (!groups.containsKey(label)) {
        groups[label] = [];
        groupOrder.add(label);
      }
      groups[label]!.add(txn);
    }

    return groupOrder
        .map(
          (label) => TransactionGroup(
            label: label,
            transactions: groups[label]!,
            onTransactionTap: onTransactionTap,
          ),
        )
        .toList();
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SectionLabel(label),
        SizedBox(height: AppSpacing.sm.h),
        ...transactions.map(
          (txn) => TransactionTile(
            transaction: txn,
            onTap: onTransactionTap != null
                ? () => onTransactionTap!(txn)
                : null,
          ),
        ),
      ],
    );
  }
}
