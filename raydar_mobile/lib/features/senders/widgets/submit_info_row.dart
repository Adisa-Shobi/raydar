import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// A reassurance/explainer row: a 36×36 leading tile + title + optional body.
/// Used on the email gate and the opt-in explainer. Pass either an [icon]
/// (with [tone] for the tile color) or a custom [leading] (e.g. a number badge).
class SubmitInfoRow extends StatelessWidget {
  const SubmitInfoRow({
    required this.title,
    this.body,
    this.icon,
    this.tone = SubmitInfoTone.neutral,
    this.leading,
    super.key,
  });

  final String title;
  final String? body;
  final IconData? icon;
  final SubmitInfoTone tone;

  /// Overrides [icon]/[tone] when a bespoke leading tile is needed.
  final Widget? leading;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    final tileColor = switch (tone) {
      SubmitInfoTone.positive => AppColors.confidenceHigh,
      SubmitInfoTone.accent => AppColors.accentBlue,
      SubmitInfoTone.neutral => colors.onSurfaceVariant,
    };
    final tileBg = switch (tone) {
      SubmitInfoTone.positive => AppColors.confidenceHigh.withValues(
        alpha: 0.10,
      ),
      SubmitInfoTone.accent => AppColors.accentBlue.withValues(alpha: 0.10),
      SubmitInfoTone.neutral => colors.surfaceContainerHigh,
    };

    final leadingTile =
        leading ??
        Container(
          width: 36.r,
          height: 36.r,
          decoration: BoxDecoration(
            color: tileBg,
            borderRadius: BorderRadius.circular(9),
          ),
          alignment: Alignment.center,
          child: Icon(icon, size: 20.r, color: tileColor),
        );

    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        leadingTile,
        AppSpacing.horizontalMd,
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                title,
                style: context.textTheme.bodyMedium?.copyWith(
                  color: colors.onSurface,
                ),
              ),
              if (body != null) ...[
                AppSpacing.verticalXs,
                Text(
                  body!,
                  style: context.textTheme.bodySmall?.copyWith(
                    color: colors.onSurfaceVariant,
                    height: 1.45,
                  ),
                ),
              ],
            ],
          ),
        ),
      ],
    );
  }
}

enum SubmitInfoTone { neutral, positive, accent }
