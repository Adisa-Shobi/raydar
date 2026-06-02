import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_cubit.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_info_row.dart';

/// Opt-in explainer: what happens to the forwarded email.
class OptInStep extends StatelessWidget {
  const OptInStep({super.key});

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final cubit = context.read<SubmitBankCubit>();

    Widget numberBadge(int n) => Container(
      width: 22.r,
      height: 22.r,
      decoration: BoxDecoration(color: colors.primary, shape: BoxShape.circle),
      alignment: Alignment.center,
      child: Text(
        '$n',
        style: context.textTheme.labelMedium?.copyWith(color: colors.onPrimary),
      ),
    );

    Widget reassurance() => Container(
      padding: EdgeInsets.all(AppSpacing.lg.w),
      decoration: BoxDecoration(
        color: AppColors.confidenceHigh.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(
            Icons.verified_user_outlined,
            size: 20.r,
            color: AppColors.confidenceHigh,
          ),
          AppSpacing.horizontalMd,
          Expanded(
            child: Text(
              'No one on our team ever sees your personal details — only the '
              'redacted structure of the email.',
              style: context.textTheme.bodySmall?.copyWith(
                color: colors.onSurface,
                height: 1.45,
              ),
            ),
          ),
        ],
      ),
    );

    return SubmitStepScaffold(
      onBack: () => context.pop(),
      body: Padding(
        padding: submitPad(context),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            submitIconTile(context, Icons.account_balance_outlined),
            AppSpacing.verticalXl,
            submitHeading(context, 'Help us add your bank'),
            AppSpacing.verticalMd,
            submitIntro(
              context,
              "You'll forward us one sample email from your bank. Here's "
              'exactly what happens to it.',
            ),
            AppSpacing.verticalXxl,
            SubmitInfoRow(
              leading: numberBadge(1),
              title: 'You forward one sample email',
              body: 'Any recent transaction alert from your bank works.',
            ),
            AppSpacing.verticalXl,
            SubmitInfoRow(
              leading: numberBadge(2),
              title: 'We remove personal info automatically',
              body:
                  'Account numbers, names and balances are removed before '
                  'anyone sees it.',
            ),
            AppSpacing.verticalXl,
            SubmitInfoRow(
              leading: numberBadge(3),
              title: 'You review the redacted version',
              body:
                  'Nothing reaches our team until you confirm it looks right.',
            ),
            AppSpacing.verticalXl,
            reassurance(),
          ],
        ),
      ),
      footer: [AppButton(label: 'Continue', onPressed: cubit.proceedToCreate)],
    );
  }
}
