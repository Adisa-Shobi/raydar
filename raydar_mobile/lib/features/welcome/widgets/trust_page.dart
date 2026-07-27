import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// Screen 4: the highest-leverage screen. Plain permission priming before
/// signup ever asks for an inbox connection.
class TrustPage extends StatelessWidget {
  const TrustPage({super.key});

  static const _reassurances = [
    (
      icon: Icons.visibility_outlined,
      title: 'Read only',
      body:
          'Raydar looks for receipts. It cannot send email or change '
          'anything.',
    ),
    (
      icon: Icons.account_balance_outlined,
      title: 'No bank login',
      body: 'We never touch your bank or your money.',
    ),
    (
      icon: Icons.lock_outline,
      title: 'Private',
      body: 'We hide your personal details before anything is saved.',
    ),
    (
      icon: Icons.delete_outline,
      title: 'Leave anytime',
      body: 'Delete all your data with one tap.',
    ),
  ];

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          AppSpacing.verticalXl,
          Text(
            'Your inbox stays yours',
            style: context.textTheme.headlineSmall?.copyWith(
              color: context.colorScheme.primary,
            ),
          ),
          AppSpacing.verticalXxxl,
          for (final r in _reassurances) ...[
            _ReassuranceRow(icon: r.icon, title: r.title, body: r.body),
            AppSpacing.verticalXxl,
          ],
        ],
      ),
    );
  }
}

class _ReassuranceRow extends StatelessWidget {
  const _ReassuranceRow({
    required this.icon,
    required this.title,
    required this.body,
  });

  final IconData icon;
  final String title;
  final String body;

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Container(
          width: 44.r,
          height: 44.r,
          decoration: BoxDecoration(
            color: AppColors.accentBlue.withValues(alpha: 0.12),
            shape: BoxShape.circle,
          ),
          child: Icon(icon, size: 22.r, color: AppColors.accentBlue),
        ),
        AppSpacing.horizontalLg,
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                title,
                style: context.textTheme.titleSmall?.copyWith(
                  fontWeight: FontWeight.w600,
                  color: context.colorScheme.onSurface,
                ),
              ),
              AppSpacing.verticalXs,
              Text(
                body,
                style: context.textTheme.bodySmall?.copyWith(
                  color: context.colorScheme.onSurfaceVariant,
                  height: 1.4,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}
