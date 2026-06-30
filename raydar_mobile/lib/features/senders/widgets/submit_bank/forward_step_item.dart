import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// A numbered step with a connector line; the badge turns green + check when
/// [done]. [last] omits the trailing connector.
class ForwardStepItem extends StatelessWidget {
  const ForwardStepItem({
    required this.n,
    required this.title,
    this.body,
    this.trailing,
    this.done = false,
    this.last = false,
    super.key,
  });

  final int n;
  final String title;
  final String? body;
  final Widget? trailing;
  final bool done;
  final bool last;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return IntrinsicHeight(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Column(
            children: [
              Container(
                width: 26.r,
                height: 26.r,
                decoration: BoxDecoration(
                  color: done
                      ? AppColors.confidenceHigh
                      : colors.surfaceContainerHigh,
                  shape: BoxShape.circle,
                ),
                alignment: Alignment.center,
                child: done
                    ? Icon(Icons.check, size: 15.r, color: colors.onPrimary)
                    : Text(
                        '$n',
                        style: context.textTheme.labelMedium?.copyWith(
                          color: colors.onSurfaceVariant,
                        ),
                      ),
              ),
              if (!last)
                Expanded(
                  child: Container(
                    width: 1.5,
                    margin: EdgeInsets.symmetric(vertical: AppSpacing.xs.h),
                    color: colors.primary.withValues(alpha: 0.1),
                  ),
                ),
            ],
          ),
          AppSpacing.horizontalMd,
          Expanded(
            child: Padding(
              padding: EdgeInsets.only(bottom: last ? 0 : AppSpacing.lg.h),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  SizedBox(height: AppSpacing.xs.h),
                  Text(
                    title,
                    style: context.textTheme.bodyMedium?.copyWith(
                      color: colors.primary,
                      height: 1.35,
                    ),
                  ),
                  if (body != null) ...[
                    AppSpacing.verticalXs,
                    Text(
                      body!,
                      style: context.textTheme.bodySmall?.copyWith(
                        color: colors.onSurfaceVariant,
                        height: 1.45,
                      ),
                    ),
                  ],
                  if (trailing != null) ...[AppSpacing.verticalSm, trailing!],
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}
