import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

const txTypes = [
  (value: 'debit', label: 'Debit'),
  (value: 'credit', label: 'Credit'),
  (value: 'reversal', label: 'Reversal'),
];

class TxTypeChipRow extends StatelessWidget {
  const TxTypeChipRow({
    required this.selected,
    required this.disabled,
    required this.onSelect,
    super.key,
  });

  final String? selected;
  final bool disabled;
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
            children: txTypes.map((tx) {
              final isSelected = selected == tx.value;
              return Padding(
                padding: EdgeInsets.only(right: AppSpacing.sm.w),
                child: Semantics(
                  button: true,
                  selected: isSelected,
                  label: tx.label,
                  child: InkWell(
                    onTap: disabled ? null : () => onSelect(tx.value),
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
                      child: Text(
                        tx.label,
                        style: context.textTheme.labelMedium?.copyWith(
                          color: isSelected
                              ? colors.onPrimary
                              : colors.onSurfaceVariant,
                          fontWeight: FontWeight.w500,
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
