import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';

class TxTypeChipRow extends StatelessWidget {
  const TxTypeChipRow({
    required this.selected,
    required this.disabled,
    required this.onSelect,
    this.disabledTypes = const {},
    super.key,
  });

  final String? selected;

  /// Whole-row disable (e.g. while a request is in flight).
  final bool disabled;

  /// type → coverage status ("live" | "in_review"). These chips are
  /// individually untappable, with a mini-label saying why.
  final Map<String, String> disabledTypes;
  final ValueChanged<String> onSelect;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'Transaction type',
          style: context.textTheme.bodySmall?.copyWith(
            color: colors.onSurfaceVariant,
          ),
        ),
        SizedBox(height: AppSpacing.sm.h),
        Opacity(
          opacity: disabled ? 0.4 : 1.0,
          child: Row(
            children: submittableTxTypes.map((tx) {
              final isSelected = selected == tx.value;
              final takenStatus = disabledTypes[tx.value];
              final isTaken = takenStatus != null;
              final isLive = takenStatus == coverageStatusLive;
              return Padding(
                padding: EdgeInsets.only(right: AppSpacing.sm.w),
                child: Semantics(
                  button: true,
                  selected: isSelected,
                  enabled: !disabled && !isTaken,
                  label: isTaken
                      ? '${tx.label}, ${isLive ? 'already covered' : 'in review'}'
                      : tx.label,
                  excludeSemantics: true,
                  child: Opacity(
                    opacity: isTaken ? 0.4 : 1.0,
                    child: InkWell(
                      onTap: disabled || isTaken
                          ? null
                          : () => onSelect(tx.value),
                      borderRadius: BorderRadius.circular(8),
                      child: Container(
                        padding: EdgeInsets.symmetric(
                          vertical: AppSpacing.md.h,
                          horizontal: AppSpacing.lg.w,
                        ),
                        constraints: BoxConstraints(minHeight: 44.h),
                        decoration: BoxDecoration(
                          color: isSelected
                              ? colors.primary
                              : colors.surfaceContainerHigh,
                          borderRadius: BorderRadius.circular(8),
                        ),
                        alignment: Alignment.center,
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Text(
                              tx.label,
                              style: context.textTheme.labelMedium?.copyWith(
                                color: isSelected
                                    ? colors.onPrimary
                                    : colors.onSurfaceVariant,
                                fontWeight: FontWeight.w500,
                              ),
                            ),
                            if (isTaken)
                              Text(
                                isLive ? 'Covered' : 'In review',
                                style: context.textTheme.labelSmall?.copyWith(
                                  color: colors.onSurfaceVariant,
                                ),
                              ),
                          ],
                        ),
                      ),
                    ),
                  ),
                ),
              );
            }).toList(),
          ),
        ),
      ],
    );
  }
}
