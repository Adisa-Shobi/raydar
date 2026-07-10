import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/pill.dart';

class ActionBanner extends StatelessWidget {
  const ActionBanner({
    required this.message,
    required this.actionLabel,
    required this.onAction,
    this.icon = Icons.info_outline,
    this.isLocked = false,
    this.onDismiss,
    super.key,
  });

  final String message;
  final String actionLabel;
  final VoidCallback onAction;
  final IconData icon;

  /// Mutes the accent color and pins a PLUS pill to the top-right corner;
  /// purely visual, caller owns [onAction].
  final bool isLocked;

  /// Optional close (×) affordance for dismissible banners. Null hides it.
  final VoidCallback? onDismiss;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final accent = isLocked ? colors.onSurfaceVariant : colors.primary;

    final content = Row(
      children: [
        Icon(icon, color: accent, size: 20.r),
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
            color: accent,
            fontWeight: FontWeight.w600,
          ),
        ),
        AppSpacing.horizontalXs,
        Icon(Icons.chevron_right, color: accent, size: 16.r),
      ],
    );

    // Dismiss is its own tap target next to the action, not an overlay badge
    // on top of it — the two must never compete for the same touch area.
    final dismissButton = onDismiss == null
        ? null
        : Material(
            color: Colors.transparent,
            child: InkWell(
              onTap: onDismiss,
              borderRadius: BorderRadius.circular(999),
              child: Padding(
                padding: EdgeInsets.all(AppSpacing.xs.w),
                child: Icon(
                  Icons.close,
                  color: colors.onSurfaceVariant,
                  size: 16.r,
                ),
              ),
            ),
          );

    return Material(
      color: accent.withValues(alpha: 0.05),
      borderRadius: BorderRadius.circular(12.r),
      clipBehavior: Clip.antiAlias,
      child: Stack(
        children: [
          Row(
            children: [
              Expanded(
                child: InkWell(
                  onTap: onAction,
                  splashColor: isLocked ? Colors.transparent : null,
                  highlightColor: isLocked ? Colors.transparent : null,
                  child: Padding(
                    padding: EdgeInsets.only(
                      left: AppSpacing.lg.w,
                      top: AppSpacing.lg.w,
                      bottom: AppSpacing.lg.w,
                      right: dismissButton == null
                          ? AppSpacing.lg.w
                          : AppSpacing.sm.w,
                    ),
                    // Dimming (not just recoloring) is what actually reads
                    // as "inactive" — a plain color swap still looks tappable.
                    child: isLocked
                        ? Opacity(opacity: 0.5, child: content)
                        : content,
                  ),
                ),
              ),
              if (dismissButton != null)
                Padding(
                  padding: EdgeInsets.only(right: AppSpacing.sm.w),
                  child: dismissButton,
                ),
            ],
          ),
          if (isLocked)
            Positioned(
              top: AppSpacing.xs.h,
              right: AppSpacing.xs.w,
              child: Pill(
                label: 'PLUS',
                backgroundColor: colors.primaryContainer,
                labelStyle: context.textTheme.labelSmall?.copyWith(
                  color: colors.onPrimaryContainer,
                  fontWeight: FontWeight.bold,
                  fontSize: 10.sp,
                ),
                leading: Icon(
                  Icons.lock_outline,
                  size: 12.r,
                  color: colors.onPrimaryContainer,
                ),
                padding: EdgeInsets.symmetric(horizontal: 6.w, vertical: 2.h),
              ),
            ),
        ],
      ),
    );
  }
}
