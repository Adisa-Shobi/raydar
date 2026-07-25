import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

/// Three-stat row: spent so far, typical by now, days left. Kept even
/// though the ring is gone — the design still wants the concrete totals,
/// just below the trend line instead of inside a ring.
class BudgetTotalsRow extends StatelessWidget {
  const BudgetTotalsRow({
    required this.spentSoFar,
    required this.typicalByNow,
    required this.daysLeft,
    super.key,
  });

  final String spentSoFar;

  /// Null when there isn't enough history for a baseline yet — shows "Not yet".
  final String? typicalByNow;
  final int daysLeft;

  @override
  Widget build(BuildContext context) {
    // Amount columns are wider than the day count: both "spent" and
    // "typical" can hold long currency strings (e.g. NGN 481,684.53) while
    // "days left" is only ever a small integer. Gutters keep the columns
    // from butting into each other.
    return AppCard(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            flex: 3,
            child: _Stat(label: 'Spent so far', value: spentSoFar),
          ),
          SizedBox(width: AppSpacing.md.w),
          Expanded(
            flex: 3,
            child: _Stat(
              label: 'Typical by now',
              value: typicalByNow ?? 'Not yet',
            ),
          ),
          SizedBox(width: AppSpacing.md.w),
          Expanded(
            flex: 2,
            child: _Stat(label: 'Days left', value: '$daysLeft'),
          ),
        ],
      ),
    );
  }
}

class _Stat extends StatelessWidget {
  const _Stat({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        // Shrink-to-fit rather than ellipsis: truncating a currency value
        // hides digits ("$12,345.67" -> "$12,34…"), which a money screen
        // can't afford.
        FittedBox(
          fit: BoxFit.scaleDown,
          alignment: Alignment.centerLeft,
          child: Text(
            value,
            maxLines: 1,
            style: context.textTheme.titleMedium?.copyWith(
              fontWeight: FontWeight.w700,
              color: context.colorScheme.primary,
            ),
          ),
        ),
        SizedBox(height: AppSpacing.xs.h),
        Text(
          label.toUpperCase(),
          maxLines: 1,
          softWrap: false,
          overflow: TextOverflow.ellipsis,
          style: context.textTheme.labelSmall?.copyWith(
            color: context.colorScheme.onSurfaceVariant.withValues(alpha: 0.7),
            letterSpacing: 0.5,
          ),
        ),
      ],
    );
  }
}
