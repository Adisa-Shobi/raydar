import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:purchases_flutter/purchases_flutter.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/plus/cubit/plus_paywall_state.dart';

/// Monthly vs annual selection. Stacked full-width radio rows so long localized
/// price strings never clip; annual leads and carries the savings badge.
class PlanSelector extends StatelessWidget {
  const PlanSelector({
    required this.monthly,
    required this.annual,
    required this.selected,
    required this.savingsPercent,
    required this.onSelect,
    super.key,
  });

  final Package? monthly;
  final Package? annual;
  final PlusPlan selected;
  final int? savingsPercent;
  final ValueChanged<PlusPlan> onSelect;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        if (annual != null)
          _PlanRow(
            name: 'Annual',
            price: annual!.storeProduct.priceString,
            period: 'per year',
            sub: 'Billed annually',
            badge: savingsPercent != null ? 'Save $savingsPercent%' : null,
            selected: selected == PlusPlan.annual,
            onTap: () => onSelect(PlusPlan.annual),
            semanticLabel:
                'Annual, ${annual!.storeProduct.priceString} per year'
                '${savingsPercent != null ? ', save $savingsPercent percent' : ''}',
          ),
        if (annual != null && monthly != null) AppSpacing.verticalSm,
        if (monthly != null)
          _PlanRow(
            name: 'Monthly',
            price: monthly!.storeProduct.priceString,
            period: 'per month',
            selected: selected == PlusPlan.monthly,
            onTap: () => onSelect(PlusPlan.monthly),
            semanticLabel:
                'Monthly, ${monthly!.storeProduct.priceString} per month',
          ),
      ],
    );
  }
}

class _PlanRow extends StatelessWidget {
  const _PlanRow({
    required this.name,
    required this.price,
    required this.period,
    required this.selected,
    required this.onTap,
    required this.semanticLabel,
    this.sub,
    this.badge,
  });

  final String name;
  final String price;
  final String period;
  final bool selected;
  final VoidCallback onTap;
  final String semanticLabel;
  final String? sub;
  final String? badge;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Semantics(
      button: true,
      inMutuallyExclusiveGroup: true,
      selected: selected,
      label: semanticLabel,
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(12.r),
        child: Container(
          constraints: BoxConstraints(minHeight: 44.h),
          padding: EdgeInsets.symmetric(
            horizontal: AppSpacing.lg.w,
            vertical: AppSpacing.md.h,
          ),
          decoration: BoxDecoration(
            // Tonal fill (interactive surface on the canvas); selection is shown
            // by the accent ring + filled radio, not an opaque resting border.
            color: colors.surfaceContainerHigh,
            borderRadius: BorderRadius.circular(12.r),
            border: selected
                ? Border.all(color: AppColors.accentBlue, width: 1.5)
                : null,
          ),
          child: Row(
            children: [
              _RadioDot(selected: selected),
              AppSpacing.horizontalMd,
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Text(
                          name,
                          style: context.textTheme.bodyLarge?.copyWith(
                            color: colors.primary,
                          ),
                        ),
                        if (badge != null) ...[
                          AppSpacing.horizontalSm,
                          Pill(
                            label: badge!,
                            backgroundColor: AppColors.accentBlue.withValues(
                              alpha: 0.12,
                            ),
                            padding: EdgeInsets.symmetric(
                              horizontal: AppSpacing.sm.w,
                              vertical: AppSpacing.xs.h,
                            ),
                            labelStyle: context.textTheme.labelSmall?.copyWith(
                              color: AppColors.accentBlue,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                        ],
                      ],
                    ),
                    if (sub != null) ...[
                      SizedBox(height: AppSpacing.xs.h),
                      Text(
                        sub!,
                        style: context.textTheme.bodySmall?.copyWith(
                          color: colors.onSurfaceVariant,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              AppSpacing.horizontalSm,
              Column(
                crossAxisAlignment: CrossAxisAlignment.end,
                children: [
                  Text(
                    price,
                    style: context.textTheme.titleMedium?.copyWith(
                      color: colors.primary,
                      fontWeight: FontWeight.w700,
                      letterSpacing: -0.2,
                    ),
                  ),
                  Text(
                    period,
                    style: context.textTheme.labelSmall?.copyWith(
                      color: colors.onSurfaceVariant,
                    ),
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _RadioDot extends StatelessWidget {
  const _RadioDot({required this.selected});

  final bool selected;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Container(
      width: 22.r,
      height: 22.r,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        color: selected ? AppColors.accentBlue : Colors.transparent,
        border: selected
            ? null
            : Border.all(
                color: colors.outlineVariant.withValues(alpha: 0.6),
                width: 1.5,
              ),
      ),
      child: selected
          ? Icon(Icons.check, size: 14.r, color: AppColors.onAccentBlue)
          : null,
    );
  }
}
