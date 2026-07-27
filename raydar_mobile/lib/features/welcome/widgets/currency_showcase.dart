import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/welcome/welcome_sample_data.dart';
import 'package:raydar_mobile/features/welcome/widgets/sample_spending_card.dart';

/// Screen 2: illustration-only currency showcase. Nothing here is
/// selectable — the real primary-currency choice happens after signup in
/// onboarding preferences, so this screen collects no state.
class CurrencyShowcase extends StatelessWidget {
  const CurrencyShowcase({super.key});

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          AppSpacing.verticalXl,
          Text(
            'Money in any currency',
            style: context.textTheme.headlineSmall?.copyWith(
              color: context.colorScheme.primary,
            ),
          ),
          AppSpacing.verticalSm,
          Text(
            'Spend in more than one currency? Raydar brings it all into '
            'one total you can actually read.',
            style: context.textTheme.bodyMedium?.copyWith(
              color: context.colorScheme.onSurfaceVariant,
            ),
          ),
          AppSpacing.verticalXxxl,
          GridView.count(
            crossAxisCount: 3,
            shrinkWrap: true,
            physics: const NeverScrollableScrollPhysics(),
            crossAxisSpacing: AppSpacing.sm.w,
            mainAxisSpacing: AppSpacing.sm.h,
            childAspectRatio: 0.95,
            children: sampleCurrencies
                .map((c) => _CurrencyTile(symbol: c.symbol, name: c.name))
                .toList(),
          ),
          AppSpacing.verticalXl,
          Row(
            children: [
              Expanded(
                child: Divider(
                  color: context.colorScheme.outlineVariant.withValues(
                    alpha: 0.5,
                  ),
                ),
              ),
              Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.sm.w),
                child: Text(
                  'ALL TOGETHER',
                  style: context.textTheme.labelSmall?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                    fontWeight: FontWeight.w700,
                    letterSpacing: 1.5,
                  ),
                ),
              ),
              Expanded(
                child: Divider(
                  color: context.colorScheme.outlineVariant.withValues(
                    alpha: 0.5,
                  ),
                ),
              ),
            ],
          ),
          AppSpacing.verticalXl,
          AppCard(
            child: Column(
              children: [
                const SectionLabel('Your Money, One Total'),
                AppSpacing.verticalSm,
                const SampleAmountText(),
                AppSpacing.verticalSm,
                Text(
                  'Every currency, converted and added up for you',
                  textAlign: TextAlign.center,
                  style: context.textTheme.bodySmall?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
          AppSpacing.verticalXl,
        ],
      ),
    );
  }
}

class _CurrencyTile extends StatelessWidget {
  const _CurrencyTile({required this.symbol, required this.name});

  final String symbol;
  final String name;

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(AppSpacing.md.r),
      ),
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Container(
            width: 40.r,
            height: 40.r,
            decoration: BoxDecoration(
              color: context.colorScheme.surfaceContainerLowest,
              shape: BoxShape.circle,
            ),
            child: Center(
              child: Text(
                symbol,
                style: context.textTheme.titleMedium?.copyWith(
                  fontWeight: FontWeight.w700,
                  color: context.colorScheme.primary,
                ),
              ),
            ),
          ),
          AppSpacing.verticalSm,
          Text(
            name,
            style: context.textTheme.bodyMedium?.copyWith(
              color: context.colorScheme.onSurfaceVariant,
            ),
          ),
        ],
      ),
    );
  }
}
