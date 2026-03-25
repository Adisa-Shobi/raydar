import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// A styled toggle tile with title, subtitle, switch, and optional expandable
/// child content (e.g. a threshold input) shown when the toggle is on.
///
/// Used by both the onboarding preferences screen and the notification
/// settings screen.
class NotificationToggleTile extends StatelessWidget {
  const NotificationToggleTile({
    required this.title,
    required this.subtitle,
    required this.value,
    required this.onChanged,
    this.child,
    super.key,
  });

  final String title;
  final String subtitle;
  final bool value;
  final ValueChanged<bool> onChanged;

  /// Optional widget shown below the tile when [value] is true.
  final Widget? child;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.lg.w,
        vertical: AppSpacing.md.h,
      ),
      decoration: BoxDecoration(
        color: colors.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(12.r),
        border: Border.all(
          color: colors.outlineVariant.withValues(alpha: 0.15),
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.center,
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      title,
                      style: text.bodyMedium?.copyWith(color: colors.onSurface),
                    ),
                    SizedBox(height: 2.h),
                    Text(
                      subtitle,
                      style: text.bodySmall?.copyWith(
                        color: colors.onSurfaceVariant,
                      ),
                    ),
                  ],
                ),
              ),
              SizedBox(width: AppSpacing.sm.w),
              Switch.adaptive(
                value: value,
                onChanged: onChanged,
                activeTrackColor: colors.primary,
                activeThumbColor: colors.onPrimary,
              ),
            ],
          ),
          if (value && child != null) ...[
            SizedBox(height: AppSpacing.md.h),
            Container(
              padding: EdgeInsets.only(left: AppSpacing.lg.w),
              decoration: BoxDecoration(
                border: Border(
                  left: BorderSide(
                    color: colors.primary.withValues(alpha: 0.2),
                    width: 2,
                  ),
                ),
              ),
              child: child!,
            ),
          ],
        ],
      ),
    );
  }
}
