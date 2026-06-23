import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/plus/plus.dart';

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
    this.isLocked = false,
    this.child,
    super.key,
  });

  final String title;
  final String subtitle;
  final bool value;
  final ValueChanged<bool> onChanged;
  final bool isLocked;

  /// Optional widget shown below the tile when [value] is true.
  final Widget? child;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    Widget content = Container(
      decoration: BoxDecoration(
        color: colors.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(12.r),
        border: Border.all(
          color: colors.outlineVariant.withValues(alpha: 0.15),
        ),
      ),
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          borderRadius: BorderRadius.circular(12.r),
          onTap: isLocked
              ? () => showPlusPaywall(context)
              : () => onChanged(!value),
          child: Padding(
            padding: EdgeInsets.symmetric(
              horizontal: AppSpacing.lg.w,
              vertical: AppSpacing.md.h,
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
                          Row(
                            children: [
                              Flexible(
                                child: Text(
                                  title,
                                  style: text.bodyMedium?.copyWith(
                                    color: isLocked
                                        ? colors.onSurfaceVariant
                                        : colors.onSurface,
                                  ),
                                ),
                              ),
                              if (isLocked) ...[
                                SizedBox(width: AppSpacing.sm.w),
                                Pill(
                                  label: 'PLUS',
                                  backgroundColor: colors.primaryContainer,
                                  labelStyle: text.labelSmall?.copyWith(
                                    color: colors.onPrimaryContainer,
                                    fontWeight: FontWeight.bold,
                                    fontSize: 10.sp,
                                  ),
                                  leading: Icon(
                                    Icons.lock_outline,
                                    size: 12.r,
                                    color: colors.onPrimaryContainer,
                                  ),
                                  padding: EdgeInsets.symmetric(
                                    horizontal: 6.w,
                                    vertical: 2.h,
                                  ),
                                ),
                              ],
                            ],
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
                    IgnorePointer(
                      ignoring: true, // Let the row's InkWell handle the tap
                      child: Switch.adaptive(
                        value: value && !isLocked,
                        onChanged: (_) {},
                        activeTrackColor: colors.primary,
                        activeThumbColor: colors.onPrimary,
                      ),
                    ),
                  ],
                ),
                AnimatedSize(
                  duration: const Duration(milliseconds: 250),
                  curve: Curves.easeInOut,
                  alignment: Alignment.topCenter,
                  child: (value && child != null && !isLocked)
                      ? Padding(
                          padding: EdgeInsets.only(top: AppSpacing.md.h),
                          child: Container(
                            width: double.infinity,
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
                        )
                      : const SizedBox.shrink(),
                ),
              ],
            ),
          ),
        ),
      ),
    );

    return MergeSemantics(
      child: Semantics(
        button: true,
        toggled: value,
        enabled: !isLocked,
        label: title,
        hint: subtitle,
        child: content,
      ),
    );
  }
}
