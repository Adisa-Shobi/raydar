import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// Status pill for a submission. Colors map to the flow's semantics using the
/// app's existing tokens; unknown/future statuses fall back to a neutral pill
/// with a title-cased label so nothing crashes.
class SubmissionStatusChip extends StatelessWidget {
  const SubmissionStatusChip({
    super.key,
    required this.status,
    required this.rawStatus,
    this.isExpired = false,
  });

  final SubmissionStatus status;
  final String rawStatus;

  /// An `awaiting_forward` whose token lapsed reads as "Expired".
  final bool isExpired;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    final (label, color) = isExpired
        ? ('Expired', AppColors.confidenceMedium)
        : switch (status) {
            SubmissionStatus.awaitingForward => (
              'Watching',
              AppColors.accentBlue,
            ),
            SubmissionStatus.redactedPreview => (
              'Ready to review',
              AppColors.accentBlue,
            ),
            SubmissionStatus.pending => ('In review', colors.onSurfaceVariant),
            SubmissionStatus.approved => ('Approved', AppColors.confidenceHigh),
            SubmissionStatus.rejected => ('Rejected', colors.error),
            SubmissionStatus.unknown => (
              snakeCaseToTitleCase(rawStatus),
              colors.onSurfaceVariant,
            ),
          };

    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.md.w,
        vertical: AppSpacing.xs.h,
      ),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.10),
        borderRadius: BorderRadius.circular(999),
      ),
      child: Text(
        label,
        style: context.textTheme.labelSmall?.copyWith(
          color: color,
          fontWeight: FontWeight.w600,
        ),
      ),
    );
  }
}
