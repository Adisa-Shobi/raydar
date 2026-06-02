import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class PrivacyCard extends StatelessWidget {
  const PrivacyCard({this.icon, this.title, this.body, super.key});

  /// Optional overrides; default to the email-scanning privacy copy.
  final IconData? icon;
  final String? title;
  final String? body;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: EdgeInsets.all(AppSpacing.lg.w),
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(AppSpacing.md.r),
        border: Border.all(color: context.colorScheme.outlineVariant),
      ),
      child: Column(
        children: [
          Icon(
            icon ?? Icons.lock_outline,
            size: 32.r,
            color: context.colorScheme.primary,
          ),
          AppSpacing.verticalMd,
          Text(
            title ?? 'Privacy First',
            style: context.textTheme.titleMedium?.copyWith(
              fontWeight: FontWeight.w600,
              color: context.colorScheme.primary,
            ),
          ),
          AppSpacing.verticalSm,
          Text(
            body ??
                'We use read-only access to scan emails only from financial '
                    'senders you configure. We never read other emails.',
            style: context.textTheme.bodySmall?.copyWith(
              color: context.colorScheme.onSurfaceVariant,
              height: 1.5,
            ),
            textAlign: TextAlign.center,
          ),
        ],
      ),
    );
  }
}
