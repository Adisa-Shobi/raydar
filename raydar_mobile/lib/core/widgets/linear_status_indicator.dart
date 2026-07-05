import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class LinearStatusIndicator extends StatelessWidget {
  const LinearStatusIndicator({
    required this.title,
    required this.subtitle,
    required this.progress,
    this.disclaimer,
    super.key,
  });

  final String title;
  final String subtitle;
  final double progress;
  final String? disclaimer;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final textTheme = context.textTheme;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Text(
              title,
              style: textTheme.bodySmall?.copyWith(color: colors.onSurface),
            ),
            Text(
              subtitle,
              style: textTheme.labelSmall?.copyWith(
                color: colors.primary,
                fontWeight: FontWeight.w600,
              ),
            ),
          ],
        ),
        AppSpacing.verticalSm,
        ClipRRect(
          borderRadius: BorderRadius.circular(4.r),
          child: LinearProgressIndicator(
            value: progress,
            backgroundColor: colors.primary.withValues(alpha: 0.1),
            color: colors.primary,
            minHeight: 4.h,
          ),
        ),
        if (disclaimer != null) ...[
          AppSpacing.verticalSm,
          Text(
            disclaimer!,
            style: textTheme.labelSmall?.copyWith(
              color: colors.onSurfaceVariant,
            ),
          ),
        ],
      ],
    );
  }
}
