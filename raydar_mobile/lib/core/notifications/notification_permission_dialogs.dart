import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

/// Shows the value-sell dialog for a not-yet-asked permission state.
/// Returns `true` if the user chose to turn notifications on.
Future<bool?> showNotificationValueDialog(BuildContext context) {
  return showDialog<bool>(
    context: context,
    barrierColor: context.colorScheme.primary.withValues(alpha: 0.5),
    builder: (context) => _NotificationDialogCard(
      icon: Icons.notifications_none,
      iconColor: AppColors.accentBlue,
      title: 'Stay ahead of your money',
      body: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            'Turn on notifications and Raydar will:',
            style: context.textTheme.bodyMedium?.copyWith(
              fontSize: 14.sp,
              color: context.colorScheme.onSurfaceVariant,
              height: 1.5,
            ),
          ),
          AppSpacing.verticalSm,
          _Bullet(
            icon: Icons.bolt,
            text: 'Give you a heads-up the moment a transaction lands',
          ),
          AppSpacing.verticalXs,
          _Bullet(
            icon: Icons.flag_outlined,
            text: 'Flag anything unusual before it becomes a problem',
          ),
          AppSpacing.verticalXs,
          _Bullet(
            icon: Icons.calendar_today_outlined,
            text: 'Send one weekly spending summary, no spam, ever',
          ),
        ],
      ),
      footnote: 'Next, your phone will ask you to confirm.',
      primaryLabel: 'Turn on notifications',
      primaryIcon: null,
      secondaryLabel: 'Not now',
    ),
  );
}

/// Shows the re-enable guidance dialog for an already-blocked permission
/// state. Returns `true` if the user chose to open Settings.
Future<bool?> showNotificationBlockedDialog(BuildContext context) {
  return showDialog<bool>(
    context: context,
    barrierColor: context.colorScheme.primary.withValues(alpha: 0.5),
    builder: (context) => _NotificationDialogCard(
      icon: Icons.notifications_off_outlined,
      iconColor: AppColors.confidenceMedium,
      title: 'Notifications are off',
      body: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            "You've got notifications turned off, so we can't reach you "
            'about new transactions or anything that needs your review.',
            style: context.textTheme.bodyMedium?.copyWith(
              fontSize: 14.sp,
              color: context.colorScheme.onSurfaceVariant,
              height: 1.5,
            ),
          ),
          AppSpacing.verticalSm,
          Text(
            'To turn them back on, open Settings and enable notifications '
            'for Raydar.',
            style: context.textTheme.bodyMedium?.copyWith(
              fontSize: 14.sp,
              color: context.colorScheme.onSurfaceVariant,
              height: 1.5,
            ),
          ),
        ],
      ),
      footnote: null,
      primaryLabel: 'Open Settings',
      primaryIcon: Icons.north_east,
      secondaryLabel: 'Not now',
    ),
  );
}

class _Bullet extends StatelessWidget {
  const _Bullet({required this.icon, required this.text});

  final IconData icon;
  final String text;

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(icon, size: 16.r, color: AppColors.accentBlue),
        AppSpacing.horizontalSm,
        Expanded(
          child: Text(
            text,
            style: context.textTheme.bodyMedium?.copyWith(
              fontSize: 14.sp,
              color: context.colorScheme.onSurface,
              height: 1.4,
            ),
          ),
        ),
      ],
    );
  }
}

class _NotificationDialogCard extends StatelessWidget {
  const _NotificationDialogCard({
    required this.icon,
    required this.iconColor,
    required this.title,
    required this.body,
    required this.footnote,
    required this.primaryLabel,
    required this.primaryIcon,
    required this.secondaryLabel,
  });

  final IconData icon;
  final Color iconColor;
  final String title;
  final Widget body;
  final String? footnote;
  final String primaryLabel;
  final IconData? primaryIcon;
  final String secondaryLabel;

  @override
  Widget build(BuildContext context) {
    return Dialog(
      backgroundColor: context.colorScheme.surfaceContainerLowest,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
      child: Padding(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.xl.w,
          vertical: AppSpacing.xl.h,
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Container(
              width: 40.r,
              height: 40.r,
              decoration: BoxDecoration(
                color: iconColor.withValues(alpha: 0.1),
                borderRadius: BorderRadius.circular(11),
              ),
              child: Icon(icon, color: iconColor, size: 22.r),
            ),
            AppSpacing.verticalLg,
            Text(
              title,
              style: context.textTheme.titleLarge?.copyWith(
                fontSize: 19.sp,
                color: context.colorScheme.primary,
                letterSpacing: -0.2,
              ),
            ),
            AppSpacing.verticalSm,
            body,
            if (footnote != null) ...[
              AppSpacing.verticalSm,
              Text(
                footnote!,
                style: context.textTheme.bodySmall?.copyWith(
                  color: context.colorScheme.onSurfaceVariant,
                ),
              ),
            ],
            AppSpacing.verticalXl,
            SizedBox(
              width: double.infinity,
              child: AppButton(
                label: primaryLabel,
                icon: primaryIcon,
                iconAlignment: IconAlignment.end,
                onPressed: () => Navigator.of(context).pop(true),
              ),
            ),
            AppSpacing.verticalSm,
            SizedBox(
              width: double.infinity,
              child: AppButton(
                label: secondaryLabel,
                variant: AppButtonVariant.text,
                onPressed: () => Navigator.of(context).pop(false),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
