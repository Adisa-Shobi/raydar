import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// A single-select toggle chip with primary fill when selected.
class ToggleChip extends StatelessWidget {
  const ToggleChip({
    required this.label,
    required this.isSelected,
    required this.onTap,
    this.selectedColor,
    super.key,
  });

  final String label;
  final bool isSelected;
  final VoidCallback onTap;

  /// Override the selected fill color. Defaults to `colorScheme.primary`.
  final Color? selectedColor;

  @override
  Widget build(BuildContext context) {
    final fillColor = selectedColor ?? context.colorScheme.primary;

    return GestureDetector(
      onTap: onTap,
      child: Container(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.md.w,
          vertical: AppSpacing.sm.h,
        ),
        decoration: BoxDecoration(
          color: isSelected
              ? fillColor
              : context.colorScheme.surfaceContainerHigh,
          borderRadius: BorderRadius.circular(8),
        ),
        child: Text(
          label,
          style: context.textTheme.bodySmall?.copyWith(
            color: isSelected
                ? context.colorScheme.onPrimary
                : context.colorScheme.onSurfaceVariant,
          ),
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
        ),
      ),
    );
  }
}
