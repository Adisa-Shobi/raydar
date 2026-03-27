import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

/// A card displaying confidence score and review status badges.
class ReviewSummaryCard extends StatelessWidget {
  const ReviewSummaryCard({
    required this.confidenceScore,
    required this.reviewStatus,
    super.key,
  });

  final double confidenceScore;
  final String reviewStatus;

  @override
  Widget build(BuildContext context) {
    final confidence = ConfidenceLevel.fromScore(confidenceScore);
    final percentage = (confidenceScore * 100).toInt();
    final statusDisplay = ReviewStatusDisplay.fromString(
      reviewStatus,
      context.colorScheme,
    );

    return Container(
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: context.colorScheme.outlineVariant.withValues(alpha: 0.25),
        ),
      ),
      padding: EdgeInsets.all(AppSpacing.xl.r),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            'Review Summary',
            style: context.textTheme.titleSmall?.copyWith(
              color: context.colorScheme.primary,
            ),
          ),
          SizedBox(height: AppSpacing.xs.h),
          Text(
            'System confidence & status',
            style: context.textTheme.bodySmall?.copyWith(
              color: context.colorScheme.onSurfaceVariant,
            ),
          ),
          SizedBox(height: AppSpacing.xxl.h),
          Row(
            children: [
              Expanded(
                child: _BadgeField(
                  label: 'Confidence',
                  color: confidence.color,
                  text: '${confidence.displayName} ($percentage%)',
                  showDot: true,
                ),
              ),
              SizedBox(width: AppSpacing.xxl.w),
              Expanded(
                child: _BadgeField(
                  label: 'Review Status',
                  color: statusDisplay.textColor,
                  backgroundColor: statusDisplay.backgroundColor,
                  text: statusDisplay.displayName,
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

/// A label + colored badge used inside [ReviewSummaryCard].
class _BadgeField extends StatelessWidget {
  const _BadgeField({
    required this.label,
    required this.color,
    required this.text,
    this.backgroundColor,
    this.showDot = false,
  });

  final String label;
  final Color color;
  final String text;
  final Color? backgroundColor;
  final bool showDot;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SectionLabel(label),
        SizedBox(height: AppSpacing.sm.h),
        Container(
          padding: EdgeInsets.symmetric(
            horizontal: AppSpacing.md.w,
            vertical: AppSpacing.sm.h,
          ),
          decoration: BoxDecoration(
            color: backgroundColor ?? color.withValues(alpha: 0.08),
            borderRadius: BorderRadius.circular(8),
            border: Border.all(color: color.withValues(alpha: 0.15)),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              if (showDot) ...[
                Container(
                  width: 6.r,
                  height: 6.r,
                  decoration: BoxDecoration(
                    color: color,
                    shape: BoxShape.circle,
                  ),
                ),
                SizedBox(width: AppSpacing.sm.w),
              ],
              Text(
                text,
                style: context.textTheme.labelSmall?.copyWith(
                  fontWeight: FontWeight.w700,
                  color: color,
                  letterSpacing: 1,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}
