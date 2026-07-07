import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/feature_flags/flag.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// A single Plus feature: monochrome glyph + title + one-line description. Each
/// is gated by its own [flag] so rows can be turned on/off independently.
class PlusFeature {
  const PlusFeature({
    required this.icon,
    required this.title,
    required this.description,
    required this.flag,
  });

  final IconData icon;
  final String title;
  final String description;
  final Flag flag;
}

/// The aspirational Plus feature catalog. The cubit filters this to the rows
/// whose [PlusFeature.flag] is enabled, so the rendered list is variable-length
/// and reads intentionally at any count.
const plusFeatures = <PlusFeature>[
  PlusFeature(
    icon: Icons.auto_awesome_outlined,
    title: 'AI auto-categorization',
    description: 'Every transaction, auto-sorted.',
    flag: Flag.plusFeatureAi,
  ),
  PlusFeature(
    icon: Icons.document_scanner_outlined,
    title: 'Smart receipt parsing',
    description: 'No templates needed to add banks.',
    flag: Flag.plusFeatureAi,
  ),
  PlusFeature(
    icon: Icons.event_repeat_outlined,
    title: 'Recurring detection',
    description: 'Spot every subscription.',
    flag: Flag.plusFeatureRecurring,
  ),
  PlusFeature(
    icon: Icons.show_chart,
    title: 'Insights & forecasting',
    description: 'See where your money trends.',
    flag: Flag.plusFeatureInsights,
  ),
  PlusFeature(
    icon: Icons.sell_outlined,
    title: 'Custom categories',
    description: 'Organize spending your way.',
    flag: Flag.plusFeatureCustomCategories,
  ),
  PlusFeature(
    icon: Icons.notifications_outlined,
    title: 'Budget alerts',
    description: 'Know before you overspend.',
    flag: Flag.plusFeatureBudgetAlerts,
  ),
  PlusFeature(
    icon: Icons.people_outline,
    title: 'Household accounts',
    description: 'Track money together.',
    flag: Flag.plusFeatureHousehold,
  ),
  PlusFeature(
    icon: Icons.account_balance_outlined,
    title: 'Net worth tracking',
    description: 'Your full picture, in one number.',
    flag: Flag.plusFeatureNetWorth,
  ),
  PlusFeature(
    icon: Icons.receipt_long_outlined,
    title: 'Tax export pack',
    description: 'Year-end exports, ready to file.',
    flag: Flag.plusFeatureTaxExport,
  ),
];

/// Editorial feature list inside one tonal card — space between rows, no
/// dividers, no circle-chip grid. Renders only the features passed in.
class PlusFeatureList extends StatelessWidget {
  const PlusFeatureList({required this.features, super.key});

  final List<PlusFeature> features;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Container(
      width: double.infinity,
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.xl.w,
        vertical: AppSpacing.xl.h,
      ),
      decoration: BoxDecoration(
        color: colors.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(16.r),
      ),
      child: Column(
        children: [
          for (var i = 0; i < features.length; i++) ...[
            if (i > 0) AppSpacing.verticalXl,
            _FeatureRow(feature: features[i]),
          ],
        ],
      ),
    );
  }
}

class _FeatureRow extends StatelessWidget {
  const _FeatureRow({required this.feature});

  final PlusFeature feature;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(
          padding: EdgeInsets.only(top: AppSpacing.xxs.h),
          child: Icon(
            feature.icon,
            size: AppSpacing.lg.r,
            color: colors.onSurface,
          ),
        ),
        AppSpacing.horizontalLg,
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                feature.title,
                style: context.textTheme.bodyMedium?.copyWith(
                  color: colors.onSurface,
                  height: 1.3,
                ),
              ),
              SizedBox(height: AppSpacing.xxs.h),
              Text(
                feature.description,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: context.textTheme.labelLarge?.copyWith(
                  color: colors.onSurfaceVariant,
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
