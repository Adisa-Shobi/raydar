import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/plus/screens/plus_paywall_screen.dart';
import 'package:raydar_mobile/features/plus/widgets/plus_wordmark.dart';

/// Flag-gated Plus entry for Settings. Free users see a promo card that opens
/// the paywall; existing members see a quiet, non-interactive status row (the
/// manage view is a fast-follow, so this row intentionally doesn't navigate yet).
class PlusSettingsEntry extends StatelessWidget {
  const PlusSettingsEntry({super.key});

  @override
  Widget build(BuildContext context) {
    final hasPlus = context.watch<EntitlementCubit>().state.hasPlus;
    return hasPlus ? const _PlusMemberRow() : const _PlusPromoCard();
  }
}

class _PlusPromoCard extends StatelessWidget {
  const _PlusPromoCard();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Material(
      color: colors.primary,
      borderRadius: BorderRadius.circular(16.r),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: () => showPlusPaywall(context),
        child: Padding(
          padding: EdgeInsets.all(AppSpacing.lg.w),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              PlusWordmark(showMark: false, color: colors.onPrimary),
              SizedBox(height: AppSpacing.xs.h),
              Text(
                "Unlock Raydar's power features",
                style: context.textTheme.bodySmall?.copyWith(
                  color: colors.onPrimary.withValues(alpha: 0.72),
                ),
              ),
              AppSpacing.verticalMd,
              Pill(
                label: 'Try Plus free',
                backgroundColor: colors.onPrimary.withValues(alpha: 0.12),
                labelStyle: context.textTheme.bodySmall?.copyWith(
                  color: colors.onPrimary,
                ),
                trailing: Icon(
                  Icons.arrow_forward,
                  size: 15.r,
                  color: colors.onPrimary,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _PlusMemberRow extends StatelessWidget {
  const _PlusMemberRow();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.lg.w,
        vertical: AppSpacing.lg.h,
      ),
      decoration: BoxDecoration(
        color: colors.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(16.r),
        border: Border.all(
          color: colors.outlineVariant.withValues(alpha: 0.15),
        ),
      ),
      child: Row(
        children: [
          const PlusWordmark(),
          const Spacer(),
          Pill(
            label: 'Active',
            backgroundColor: colors.tertiary.withValues(alpha: 0.12),
            padding: EdgeInsets.symmetric(
              horizontal: AppSpacing.sm.w,
              vertical: AppSpacing.xs.h,
            ),
            labelStyle: context.textTheme.labelSmall?.copyWith(
              color: colors.tertiary,
              fontWeight: FontWeight.w600,
            ),
          ),
        ],
      ),
    );
  }
}
