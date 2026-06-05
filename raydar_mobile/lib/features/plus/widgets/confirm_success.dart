import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/plus/widgets/confirm_scaffold.dart';
import 'package:raydar_mobile/features/plus/widgets/plus_wordmark.dart';

/// Restrained celebration after Plus is confirmed server-side. Copy branches on
/// [inTrial] (server truth): a trial buyer sees "free until {date}", a paid
/// buyer sees the renewal date — never trial language they didn't get.
class ConfirmSuccess extends StatelessWidget {
  const ConfirmSuccess({
    required this.planLabel,
    required this.onContinue,
    this.inTrial = false,
    this.dateLabel,
    super.key,
  });

  /// e.g. "Annual · \$29.00/yr after trial" (trial) or "Annual · \$29.00/yr".
  final String planLabel;

  /// Trial-end date when [inTrial], otherwise the renewal date. May be null.
  final String? dateLabel;
  final bool inTrial;
  final VoidCallback onContinue;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return ConfirmScaffold(
      contentPadding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
      buttonLabel: 'Continue',
      onButton: onContinue,
      content: [
        const CheckDisc(size: 92, solid: true),
        AppSpacing.verticalXl,
        const PlusWordmark(),
        AppSpacing.verticalSm,
        Text(
          'Welcome to Plus',
          style: context.textTheme.headlineSmall?.copyWith(
            color: colors.primary,
            fontWeight: FontWeight.w700,
            letterSpacing: -0.5,
          ),
        ),
        AppSpacing.verticalMd,
        Text(
          _body,
          textAlign: TextAlign.center,
          style: context.textTheme.bodyMedium?.copyWith(
            color: colors.onSurfaceVariant,
            height: 1.5,
          ),
        ),
        AppSpacing.verticalXl,
        Pill(
          label: planLabel,
          backgroundColor: colors.surfaceContainerLow,
          padding: EdgeInsets.symmetric(
            horizontal: AppSpacing.lg.w,
            vertical: AppSpacing.sm.h,
          ),
          leading: Icon(
            Icons.schedule,
            size: 15.r,
            color: AppColors.accentBlue,
          ),
          labelStyle: context.textTheme.bodySmall?.copyWith(
            color: colors.onSurface,
          ),
        ),
      ],
    );
  }

  String get _body {
    if (inTrial && dateLabel != null) {
      return 'Your power features are live. Free until $dateLabel — cancel '
          "anytime before then and you won't be charged.";
    }
    if (dateLabel != null) {
      return 'Your power features are live. Renews $dateLabel.';
    }
    return 'Your power features are live.';
  }
}
