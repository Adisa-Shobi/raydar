import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/currency_formatter.dart';
import 'package:raydar_mobile/features/welcome/welcome_sample_data.dart';
import 'package:raydar_mobile/features/welcome/widgets/sample_spending_card.dart';

/// Screen 1: the hook. A literal, non-interactive shot of the real spending
/// dashboard — no grouping, just a total and a few labeled rows.
class HookPage extends StatelessWidget {
  const HookPage({super.key});

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          AppSpacing.verticalXl,
          SampleSpendingCard(
            subtitle: Row(
              children: [
                Icon(
                  Icons.arrow_upward_rounded,
                  size: 14.r,
                  color: context.colorScheme.onSurfaceVariant,
                ),
                SizedBox(width: 4.w),
                Text(
                  '$sampleSpendTrendPercent% vs last month · '
                  '${sampleTransactions.length} payments found',
                  style: context.textTheme.bodySmall?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
            rows: [
              for (final t in sampleSpendRows)
                _PreviewTransactionRow(transaction: t),
            ],
          ),
          AppSpacing.verticalXxl,
          Text(
            'Every payment, tracked for you',
            style: context.textTheme.headlineSmall?.copyWith(
              color: context.colorScheme.primary,
            ),
          ),
          AppSpacing.verticalSm,
          Text(
            'Raydar reads your receipt emails and labels every payment '
            'automatically. No typing. No bank login.',
            style: context.textTheme.bodyMedium?.copyWith(
              color: context.colorScheme.onSurfaceVariant,
            ),
          ),
          AppSpacing.verticalXl,
        ],
      ),
    );
  }
}

/// Not the real TransactionTile — illustrative row, unsigned amount.
class _PreviewTransactionRow extends StatelessWidget {
  const _PreviewTransactionRow({required this.transaction});

  final Transaction transaction;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: EdgeInsets.symmetric(vertical: AppSpacing.md.h),
      child: Row(
        children: [
          Container(
            width: 36.r,
            height: 36.r,
            decoration: BoxDecoration(
              color: context.colorScheme.surfaceContainerLow,
              shape: BoxShape.circle,
            ),
            child: Icon(
              iconForCategory(transaction.category),
              size: 18.r,
              color: context.colorScheme.onSurfaceVariant,
            ),
          ),
          AppSpacing.horizontalMd,
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  transaction.merchantName ?? Transaction.unknownMerchant,
                  style: context.textTheme.bodyLarge?.copyWith(
                    fontWeight: FontWeight.w500,
                    color: context.colorScheme.primary,
                  ),
                ),
                Text(
                  transaction.category,
                  style: context.textTheme.bodySmall?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
          Text(
            formatCurrency(
              transaction.amount,
              symbol: transaction.currencySymbol,
              decimalDigits: 2,
            ),
            style: context.textTheme.bodyLarge?.copyWith(
              fontWeight: FontWeight.w600,
              color: context.colorScheme.primary,
            ),
          ),
        ],
      ),
    );
  }
}
