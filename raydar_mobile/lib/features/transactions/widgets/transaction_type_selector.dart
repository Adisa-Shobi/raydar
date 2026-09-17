import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/transactions/cubit/log_spend_state.dart';

/// Which way the money went, as two cards rather than another text field.
class TransactionTypeSelector extends StatelessWidget {
  const TransactionTypeSelector({
    required this.value,
    required this.onChanged,
    super.key,
  });

  final SpendDirection value;
  final ValueChanged<SpendDirection> onChanged;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Expanded(
          child: _TypeCard(
            icon: Icons.arrow_upward_rounded,
            label: 'Spent',
            // Matches the debit treatment on a transaction tile's type badge.
            accent: AppColors.confidenceLow,
            isSelected: value == SpendDirection.debit,
            onTap: () => onChanged(SpendDirection.debit),
          ),
        ),
        SizedBox(width: AppSpacing.md.w),
        Expanded(
          child: _TypeCard(
            icon: Icons.arrow_downward_rounded,
            label: 'Received',
            accent: AppColors.confidenceHigh,
            isSelected: value == SpendDirection.credit,
            onTap: () => onChanged(SpendDirection.credit),
          ),
        ),
      ],
    );
  }
}

class _TypeCard extends StatelessWidget {
  const _TypeCard({
    required this.icon,
    required this.label,
    required this.accent,
    required this.isSelected,
    required this.onTap,
  });

  final IconData icon;
  final String label;
  final Color accent;
  final bool isSelected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final color = isSelected ? accent : context.colorScheme.onSurfaceVariant;

    return GestureDetector(
      onTap: onTap,
      behavior: HitTestBehavior.opaque,
      child: AppCard(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.lg.w,
          vertical: AppSpacing.lg.h,
        ),
        border: isSelected
            ? Border.all(color: accent.withValues(alpha: 0.7), width: 1.5)
            : null,
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Icon(icon, size: 18.r, color: color),
            SizedBox(width: AppSpacing.sm.w),
            Text(
              label,
              style: context.textTheme.bodyMedium?.copyWith(color: color),
            ),
          ],
        ),
      ),
    );
  }
}
