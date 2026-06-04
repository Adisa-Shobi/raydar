import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/plus/widgets/plus_wordmark.dart';

/// Paywall hero: optional trigger context line, Plus lockup, promise headline,
/// and subhead. Value-first — the eye lands on what Plus is before the price.
class PaywallHero extends StatelessWidget {
  const PaywallHero({this.contextLine, super.key});

  final String? contextLine;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (contextLine != null) ...[
          Pill(
            label: contextLine!,
            backgroundColor: AppColors.accentBlue.withValues(alpha: 0.10),
            leading: Container(
              width: 6.r,
              height: 6.r,
              decoration: const BoxDecoration(
                color: AppColors.accentBlue,
                shape: BoxShape.circle,
              ),
            ),
            labelStyle: context.textTheme.bodySmall?.copyWith(
              color: AppColors.accentBlue,
            ),
          ),
          AppSpacing.verticalLg,
        ],
        const PlusWordmark(logoSize: 44, large: true),
        AppSpacing.verticalXl,
        Text(
          'Power features for your money.',
          style: context.textTheme.headlineMedium?.copyWith(
            color: colors.primary,
            fontWeight: FontWeight.w700,
            height: 1.12,
            letterSpacing: -0.7,
          ),
        ),
        AppSpacing.verticalSm,
        Text(
          'Everything in Raydar, sharper — automated, predictive, and '
          'organized the way you want it.',
          style: context.textTheme.bodyMedium?.copyWith(
            color: colors.onSurfaceVariant,
            height: 1.5,
          ),
        ),
      ],
    );
  }
}
