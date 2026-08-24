import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_list_state.dart';
import 'package:raydar_mobile/features/transactions/widgets/filter_pill.dart';

/// Horizontal bar showing active filter pills with dismiss buttons.
class ActiveFilterBar extends StatelessWidget {
  const ActiveFilterBar({
    required this.filters,
    this.currencySymbol = '',
    this.onRemoveCategory,
    this.onRemoveAmountRange,
    this.onRemoveSender,
    this.onRemoveDateRange,
    super.key,
  });

  final TransactionFilters filters;
  final String currencySymbol;
  final VoidCallback? onRemoveCategory;
  final VoidCallback? onRemoveAmountRange;
  final VoidCallback? onRemoveSender;
  final VoidCallback? onRemoveDateRange;

  @override
  Widget build(BuildContext context) {
    final pills = <Widget>[];

    if (filters.category != null) {
      pills.add(
        FilterPill(
          label: 'CATEGORY: ${filters.category}',
          onDismiss: onRemoveCategory ?? () {},
        ),
      );
    }

    if (filters.minAmount != null || filters.maxAmount != null) {
      pills.add(
        FilterPill(
          label: _amountLabel(
            filters.minAmount,
            filters.maxAmount,
            currencySymbol,
          ),
          onDismiss: onRemoveAmountRange ?? () {},
        ),
      );
    }

    if (filters.senderId != null) {
      pills.add(
        FilterPill(
          label: 'SENDER: ${filters.senderName ?? 'Selected'}',
          onDismiss: onRemoveSender ?? () {},
        ),
      );
    }

    if (filters.dateFrom != null || filters.dateTo != null) {
      pills.add(
        FilterPill(label: 'DATE RANGE', onDismiss: onRemoveDateRange ?? () {}),
      );
    }

    return Padding(
      padding: EdgeInsets.only(
        left: AppSpacing.xl.w,
        right: AppSpacing.xl.w,
        bottom: AppSpacing.sm.h,
      ),
      child: Row(
        children: [
          Icon(
            Icons.tune,
            size: 16.r,
            color: context.colorScheme.onSurfaceVariant,
          ),
          SizedBox(width: AppSpacing.xs.w),
          Text(
            'Filters (${filters.activeCount})',
            style: context.textTheme.labelSmall?.copyWith(
              color: context.colorScheme.onSurfaceVariant,
              fontWeight: FontWeight.w600,
            ),
          ),
          SizedBox(width: AppSpacing.sm.w),
          Expanded(
            child: SingleChildScrollView(
              scrollDirection: Axis.horizontal,
              child: Row(
                children: pills
                    .map(
                      (pill) => Padding(
                        padding: EdgeInsets.only(right: AppSpacing.sm.w),
                        child: pill,
                      ),
                    )
                    .toList(),
              ),
            ),
          ),
        ],
      ),
    );
  }

  String _amountLabel(double? min, double? max, String symbol) {
    if (min != null && max != null) {
      return 'AMOUNT: $symbol${min.toStringAsFixed(0)}–$symbol${max.toStringAsFixed(0)}';
    }
    if (min != null) return 'AMOUNT: $symbol${min.toStringAsFixed(0)}+';
    return 'AMOUNT: ≤$symbol${max!.toStringAsFixed(0)}';
  }
}
