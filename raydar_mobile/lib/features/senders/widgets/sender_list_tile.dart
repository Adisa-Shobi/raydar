import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class SenderListTile extends StatelessWidget {
  const SenderListTile({
    required this.sender,
    required this.onToggleActive,
    required this.onDelete,
    super.key,
  });

  final Sender sender;
  final VoidCallback onToggleActive;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Dismissible(
      key: ValueKey(sender.id),
      background: _SwipeBackground(
        alignment: Alignment.centerLeft,
        color: sender.isActive ? colors.outlineVariant : colors.tertiary,
        icon: sender.isActive ? Icons.pause : Icons.play_arrow,
      ),
      secondaryBackground: _SwipeBackground(
        alignment: Alignment.centerRight,
        color: colors.error,
        icon: Icons.delete_outline,
      ),
      confirmDismiss: (direction) async {
        if (direction == DismissDirection.startToEnd) {
          onToggleActive();
          return false;
        }
        return _showDeleteSheet(context);
      },
      onDismissed: (_) => onDelete(),
      child: Container(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.lg.w,
          vertical: AppSpacing.md.h,
        ),
        decoration: BoxDecoration(
          color: sender.isActive
              ? colors.surfaceContainerLowest
              : colors.surfaceContainerLow.withValues(alpha: 0.3),
          borderRadius: BorderRadius.circular(12.r),
          border: Border.all(
            color: colors.outlineVariant.withValues(alpha: 0.15),
          ),
        ),
        child: Row(
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Flexible(
                        child: Text(
                          sender.providerName,
                          style: text.bodyMedium?.copyWith(
                            color: sender.isActive
                                ? colors.onSurface
                                : colors.onSurfaceVariant,
                          ),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      SizedBox(width: AppSpacing.sm.w),
                      _StatusBadge(isActive: sender.isActive),
                    ],
                  ),
                  SizedBox(height: AppSpacing.xs.h),
                  Text(
                    sender.emailPattern,
                    style: text.bodySmall?.copyWith(
                      color: sender.isActive
                          ? colors.onSurfaceVariant
                          : colors.onSurfaceVariant.withValues(alpha: 0.6),
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ],
              ),
            ),
            Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(
                  sender.isActive ? Icons.swipe_left : Icons.swipe_right,
                  size: 20.r,
                  color: colors.onSurfaceVariant.withValues(alpha: 0.25),
                ),
                SizedBox(width: AppSpacing.md.w),
                Icon(
                  Icons.more_vert,
                  size: 20.r,
                  color: colors.onSurfaceVariant.withValues(alpha: 0.25),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Future<bool> _showDeleteSheet(BuildContext context) async {
    final colors = context.colorScheme;
    final text = context.textTheme;

    final result = await showModalBottomSheet<bool>(
      context: context,
      backgroundColor: Colors.transparent,
      isScrollControlled: true,
      builder: (sheetContext) {
        return Container(
          decoration: BoxDecoration(
            color: colors.surfaceContainerLowest,
            borderRadius: BorderRadius.vertical(top: Radius.circular(32.r)),
          ),
          child: SafeArea(
            child: Padding(
              padding: EdgeInsets.fromLTRB(
                AppSpacing.xl.w,
                AppSpacing.sm.h,
                AppSpacing.xl.w,
                AppSpacing.xl.h,
              ),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  // Drag handle
                  Container(
                    width: 40.w,
                    height: 4.h,
                    margin: EdgeInsets.only(bottom: AppSpacing.lg.h),
                    decoration: BoxDecoration(
                      color: colors.outlineVariant.withValues(alpha: 0.4),
                      borderRadius: BorderRadius.circular(2.r),
                    ),
                  ),

                  SizedBox(height: AppSpacing.lg.h),

                  // Icon
                  Container(
                    width: 64.r,
                    height: 64.r,
                    decoration: BoxDecoration(
                      color: colors.error.withValues(alpha: 0.1),
                      shape: BoxShape.circle,
                    ),
                    child: Icon(
                      Icons.delete_outline,
                      color: colors.error,
                      size: 32.r,
                    ),
                  ),

                  SizedBox(height: AppSpacing.lg.h),

                  // Title
                  Text(
                    'Delete ${sender.providerName}?',
                    style: text.titleLarge?.copyWith(
                      fontWeight: FontWeight.w700,
                      color: colors.primary,
                    ),
                  ),

                  SizedBox(height: AppSpacing.sm.h),

                  // Description
                  Padding(
                    padding: EdgeInsets.symmetric(horizontal: AppSpacing.lg.w),
                    child: RichText(
                      textAlign: TextAlign.center,
                      text: TextSpan(
                        style: text.bodyMedium?.copyWith(
                          color: colors.onSurfaceVariant,
                          height: 1.5,
                        ),
                        children: [
                          const TextSpan(
                            text:
                                'This will stop tracking all future automated expense emails from ',
                          ),
                          TextSpan(
                            text: sender.providerName,
                            style: TextStyle(
                              fontWeight: FontWeight.w600,
                              color: colors.primary,
                            ),
                          ),
                          const TextSpan(text: '.'),
                        ],
                      ),
                    ),
                  ),

                  SizedBox(height: AppSpacing.xxl.h),

                  // Delete button
                  SizedBox(
                    width: double.infinity,
                    child: FilledButton(
                      onPressed: () => Navigator.pop(sheetContext, true),
                      style: FilledButton.styleFrom(
                        backgroundColor: colors.error,
                        foregroundColor: colors.onError,
                      ),
                      child: Text('Delete ${sender.providerName}'),
                    ),
                  ),

                  SizedBox(height: AppSpacing.md.h),

                  // Keep button
                  SizedBox(
                    width: double.infinity,
                    child: OutlinedButton(
                      onPressed: () => Navigator.pop(sheetContext, false),
                      child: const Text('Keep Sender'),
                    ),
                  ),
                ],
              ),
            ),
          ),
        );
      },
    );
    return result ?? false;
  }
}

class _StatusBadge extends StatelessWidget {
  const _StatusBadge({required this.isActive});

  final bool isActive;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final statusColor = isActive ? colors.tertiary : colors.outlineVariant;

    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.sm.w,
        vertical: AppSpacing.xs.h,
      ),
      decoration: BoxDecoration(
        color: statusColor.withValues(alpha: 0.1),
        borderRadius: BorderRadius.circular(4.r),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(
            width: 6.r,
            height: 6.r,
            decoration: BoxDecoration(
              color: statusColor,
              shape: BoxShape.circle,
            ),
          ),
          SizedBox(width: AppSpacing.xs.w),
          Text(
            isActive ? 'ACTIVE' : 'INACTIVE',
            style: context.textTheme.labelSmall?.copyWith(
              fontSize: 10.sp,
              fontWeight: FontWeight.w600,
              color: isActive ? colors.tertiary : colors.onSurfaceVariant,
            ),
          ),
        ],
      ),
    );
  }
}

class _SwipeBackground extends StatelessWidget {
  const _SwipeBackground({
    required this.alignment,
    required this.color,
    required this.icon,
  });

  final Alignment alignment;
  final Color color;
  final IconData icon;

  @override
  Widget build(BuildContext context) {
    return Container(
      alignment: alignment,
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.1),
        borderRadius: BorderRadius.circular(12.r),
      ),
      child: Icon(icon, color: color),
    );
  }
}
