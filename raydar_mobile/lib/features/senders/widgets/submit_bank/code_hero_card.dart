import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/countdown_text.dart';

/// Navy hero card showing the forward code, a live countdown, and a copy button.
class CodeHeroCard extends StatelessWidget {
  const CodeHeroCard({
    required this.code,
    required this.tokenExpiresAt,
    required this.copied,
    required this.onCopy,
    super.key,
  });

  final String code;
  final DateTime tokenExpiresAt;
  final bool copied;
  final VoidCallback onCopy;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final onPrimaryMuted = colors.onPrimary.withValues(alpha: 0.7);

    return Container(
      padding: EdgeInsets.all(AppSpacing.xl.w),
      decoration: BoxDecoration(
        color: colors.primary,
        borderRadius: BorderRadius.circular(16),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Text(
                'YOUR CODE',
                style: context.textTheme.labelSmall?.copyWith(
                  color: colors.onPrimary.withValues(alpha: 0.55),
                  letterSpacing: 1.6,
                ),
              ),
              Row(
                children: [
                  Icon(Icons.schedule, size: 14.r, color: onPrimaryMuted),
                  AppSpacing.horizontalXs,
                  CountdownText(
                    expiresAt: tokenExpiresAt,
                    style: context.textTheme.bodySmall?.copyWith(
                      color: onPrimaryMuted,
                    ),
                  ),
                ],
              ),
            ],
          ),
          AppSpacing.verticalMd,
          Text(
            code,
            style: context.textTheme.titleLarge?.copyWith(
              color: colors.onPrimary,
              fontWeight: FontWeight.w700,
              letterSpacing: 1.5,
            ),
          ),
          AppSpacing.verticalLg,
          SizedBox(
            width: double.infinity,
            child: FilledButton.icon(
              onPressed: onCopy,
              style: FilledButton.styleFrom(
                backgroundColor: copied
                    ? colors.onPrimary.withValues(alpha: 0.16)
                    : colors.onPrimary,
                foregroundColor: copied ? colors.onPrimary : colors.primary,
              ),
              icon: Icon(copied ? Icons.check : Icons.copy, size: 18.r),
              label: Text(copied ? 'Copied' : 'Copy code'),
            ),
          ),
        ],
      ),
    );
  }
}
