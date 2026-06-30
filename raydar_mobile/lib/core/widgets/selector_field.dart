import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// A full-width, field-styled dropdown trigger — visually identical to
/// [AppTextField] (borderless `surfaceContainerHigh` fill) but tappable to open
/// a picker. Use when a selection should read as a form field rather than a
/// pill (see [SelectorChip] for the compact filter-chip variant).
class SelectorField extends StatelessWidget {
  const SelectorField({
    required this.value,
    required this.onTap,
    this.label,
    this.placeholder,
    super.key,
  });

  /// The selected value's display text. When null/empty, [placeholder] shows.
  final String? value;
  final VoidCallback onTap;
  final String? label;
  final String? placeholder;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final hasValue = value != null && value!.isNotEmpty;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        if (label != null) ...[
          Text(
            label!,
            style: context.textTheme.labelMedium?.copyWith(
              fontWeight: FontWeight.w400,
              color: colors.onSurfaceVariant,
              letterSpacing: 0.4,
            ),
          ),
          AppSpacing.verticalSm,
        ],
        GestureDetector(
          onTap: onTap,
          behavior: HitTestBehavior.opaque,
          child: Container(
            width: double.infinity,
            padding: EdgeInsets.symmetric(horizontal: 14.w, vertical: 16.h),
            decoration: BoxDecoration(
              color: colors.surfaceContainerHigh,
              borderRadius: BorderRadius.circular(8),
            ),
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    hasValue ? value! : (placeholder ?? ''),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.textTheme.bodyLarge?.copyWith(
                      fontSize: 15.sp,
                      letterSpacing: 0,
                      color: hasValue
                          ? colors.primary
                          : colors.primary.withValues(alpha: 0.4),
                    ),
                  ),
                ),
                Icon(
                  Icons.keyboard_arrow_down,
                  size: 20.r,
                  color: colors.primary.withValues(alpha: 0.4),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}
