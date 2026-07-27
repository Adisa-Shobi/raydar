import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/currency_formatter.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/dashboard/widgets/spending_hero.dart';
import 'package:raydar_mobile/features/welcome/welcome_sample_data.dart';

/// Shared "Monthly Spending" sample card; callers supply subtitle + rows.
class SampleSpendingCard extends StatelessWidget {
  const SampleSpendingCard({
    required this.subtitle,
    required this.rows,
    super.key,
  });

  final Widget subtitle;
  final List<Widget> rows;

  @override
  Widget build(BuildContext context) {
    return AppCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Image.asset('assets/images/logo.png', width: 16.r, height: 16.r),
              AppSpacing.horizontalXs,
              const SectionLabel('Monthly Spending'),
            ],
          ),
          AppSpacing.verticalSm,
          const SampleAmountText(),
          AppSpacing.verticalXs,
          subtitle,
          AppSpacing.verticalLg,
          Divider(
            height: 1,
            color: context.colorScheme.outlineVariant.withValues(alpha: 0.5),
          ),
          ...rows,
        ],
      ),
    );
  }
}

/// The big sample total, styled like [SpendingHero]'s own amount text.
class SampleAmountText extends StatelessWidget {
  const SampleAmountText({super.key});

  @override
  Widget build(BuildContext context) {
    return Text(
      formatCurrency(sampleMonthlySpend, symbol: r'$', decimalDigits: 2),
      style: context.textTheme.displayLarge?.copyWith(
        fontSize: SpendingHero.heroFontSize.sp,
        fontWeight: FontWeight.w500,
        letterSpacing: -1.5,
        color: context.colorScheme.primary,
      ),
    );
  }
}
