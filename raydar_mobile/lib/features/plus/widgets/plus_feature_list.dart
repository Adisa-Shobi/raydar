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

/// The Plus feature catalog, limited to rows with real backend support. The
/// cubit filters this to the rows whose [PlusFeature.flag] is enabled, so the
/// rendered list is variable-length and reads intentionally at any count.
///
/// Recurring detection, insights, custom categories, household accounts, net
/// worth tracking, and tax export were removed: none has backend support
/// (`is_recurring` is hardcoded false in the template parser and never
/// requested from the AI schema; the rest have no service behind them at all).
/// Selling unbuilt features is the fastest way to make a trial not convert.
const plusFeatures = <PlusFeature>[
  PlusFeature(
    icon: Icons.auto_awesome_outlined,
    title: 'AI auto-categorization',
    description: 'Every transaction, auto-sorted.',
    flag: Flag.plusFeatureAi,
  ),
  PlusFeature(
    icon: Icons.mark_email_read_outlined,
    title: 'Auto parsing',
    description: 'No templates needed to add banks.',
    flag: Flag.plusFeatureAi,
  ),
  PlusFeature(
    icon: Icons.notifications_active_outlined,
    title: 'Spending alerts',
    description: 'Large transactions and monthly spending, flagged.',
    flag: Flag.plusFeatureBudgetAlerts,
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
