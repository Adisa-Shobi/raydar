import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';

/// Submission confirmed — thank-you + next actions.
class ConfirmedStep extends StatelessWidget {
  const ConfirmedStep({super.key});

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return SubmitStepScaffold(
      body: Padding(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.xxl.w,
          vertical: AppSpacing.huge.h,
        ),
        child: Column(
          children: [
            Container(
              width: 84.r,
              height: 84.r,
              decoration: BoxDecoration(
                color: AppColors.confidenceHigh.withValues(alpha: 0.12),
                shape: BoxShape.circle,
              ),
              alignment: Alignment.center,
              child: Icon(
                Icons.check,
                size: 42.r,
                color: AppColors.confidenceHigh,
              ),
            ),
            AppSpacing.verticalLg,
            Text(
              "Thanks, we've got it",
              style: context.textTheme.headlineSmall?.copyWith(
                color: colors.primary,
              ),
            ),
            AppSpacing.verticalSm,
            Text(
              'Our team will review your sample and build a template. '
              "We'll notify you when it's ready, usually within a few days.",
              textAlign: TextAlign.center,
              style: context.textTheme.bodyMedium?.copyWith(
                color: colors.onSurfaceVariant,
                height: 1.5,
              ),
            ),
          ],
        ),
      ),
      footer: [
        AppButton(
          label: 'View My Submissions',
          icon: Icons.list_alt_outlined,
          onPressed: () => goToMySubmissions(context),
        ),
        AppButton(
          label: 'Back to Template Library',
          variant: AppButtonVariant.text,
          onPressed: () => context.pop(),
        ),
      ],
    );
  }
}
