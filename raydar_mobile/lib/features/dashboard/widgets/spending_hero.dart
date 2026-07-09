import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/currency_formatter.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

class SpendingHero extends StatelessWidget {
  const SpendingHero({
    required this.total,
    required this.changePercent,
    required this.currencySymbol,
    this.decimalPlaces = 2,
    super.key,
  });

  static const double heroFontSize = 42;

  final Decimal total;
  final double changePercent;
  final String currencySymbol;
  final int decimalPlaces;

  @override
  Widget build(BuildContext context) {
    final isPositiveChange = changePercent >= 0;
    final hasChange = changePercent != 0;
    final formattedAmount = formatCurrency(
      total,
      symbol: currencySymbol,
      decimalDigits: decimalPlaces,
    );

    return Padding(
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(height: AppSpacing.xl.h),
          const SectionLabel('Monthly Spending'),
          SizedBox(height: AppSpacing.sm.h),
          Row(
            crossAxisAlignment: CrossAxisAlignment.center,
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Flexible(
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  alignment: Alignment.centerLeft,
                  child: Text(
                    formattedAmount,
                    style: GoogleFonts.inter(
                      fontSize: heroFontSize.sp,
                      fontWeight: FontWeight.w500,
                      letterSpacing: -1.5,
                      color: context.colorScheme.primary,
                    ),
                  ),
                ),
              ),
              if (hasChange) SizedBox(width: AppSpacing.md.w),
              if (hasChange)
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(
                      isPositiveChange
                          ? Icons.trending_up_rounded
                          : Icons.trending_down_rounded,
                      size: 18.r,
                      color: isPositiveChange
                          ? AppColors.confidenceHigh
                          : context.colorScheme.error,
                    ),
                    SizedBox(width: 4.w),
                    Text(
                      '${changePercent.abs().toStringAsFixed(0)}%',
                      style: context.textTheme.bodyMedium?.copyWith(
                        fontWeight: FontWeight.w600,
                        color: isPositiveChange
                            ? AppColors.confidenceHigh
                            : context.colorScheme.error,
                      ),
                    ),
                  ],
                ),
            ],
          ),
          SizedBox(height: AppSpacing.xs.h),
          Text(
            'Compared to last month',
            style: context.textTheme.bodySmall?.copyWith(
              color: context.colorScheme.onSurfaceVariant.withValues(
                alpha: 0.8,
              ),
            ),
          ),
          SizedBox(height: AppSpacing.lg.h),
        ],
      ),
    );
  }
}
