import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// The "forward to yourself" address chip with an inline copy button.
class EmailChip extends StatelessWidget {
  const EmailChip({
    required this.email,
    required this.copied,
    required this.onCopy,
    super.key,
  });

  final String email;
  final bool copied;
  final VoidCallback onCopy;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Row(
      children: [
        Expanded(
          child: Container(
            padding: EdgeInsets.symmetric(
              horizontal: AppSpacing.md.w,
              vertical: AppSpacing.sm.h,
            ),
            decoration: BoxDecoration(
              color: colors.surfaceContainerLow,
              borderRadius: BorderRadius.circular(8),
            ),
            child: Text(
              email,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: context.textTheme.bodySmall?.copyWith(
                color: colors.primary,
              ),
            ),
          ),
        ),
        AppSpacing.horizontalSm,
        TextButton.icon(
          onPressed: onCopy,
          style: TextButton.styleFrom(
            backgroundColor: copied
                ? AppColors.confidenceHigh.withValues(alpha: 0.12)
                : colors.surfaceContainerHigh,
            foregroundColor: copied ? AppColors.confidenceHigh : colors.primary,
            padding: EdgeInsets.symmetric(horizontal: AppSpacing.md.w),
          ),
          icon: Icon(copied ? Icons.check : Icons.copy, size: 15.r),
          label: Text(copied ? 'Copied' : 'Copy'),
        ),
      ],
    );
  }
}
