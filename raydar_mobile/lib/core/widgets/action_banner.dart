import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class ActionBanner extends StatelessWidget {
  const ActionBanner({
    required this.message,
    required this.actionLabel,
    required this.onAction,
    this.icon = Icons.info_outline,
    super.key,
  });

  final String message;
  final String actionLabel;
  final VoidCallback onAction;
  final IconData icon;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Material(
      color: colors.primary.withValues(alpha: 0.05),
      borderRadius: BorderRadius.circular(12.r),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onAction,
        child: Padding(
          padding: EdgeInsets.all(AppSpacing.lg.w),
          child: Row(
            children: [
              Icon(icon, color: colors.primary, size: 20.r),
              AppSpacing.horizontalMd,
              Expanded(
                child: Text(
                  message,
                  style: context.textTheme.bodySmall?.copyWith(
                    color: colors.onSurfaceVariant,
                  ),
                ),
              ),
              AppSpacing.horizontalSm,
              Text(
                actionLabel,
                style: context.textTheme.labelLarge?.copyWith(
                  color: colors.primary,
                  fontWeight: FontWeight.w600,
                ),
              ),
              AppSpacing.horizontalXs,
              Icon(Icons.chevron_right, color: colors.primary, size: 16.r),
            ],
          ),
        ),
      ),
    );
  }
}
