import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_cubit.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';

/// The forward token lapsed before the email arrived.
class ExpiredStep extends StatelessWidget {
  const ExpiredStep({super.key});

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<SubmitBankCubit>();
    return SubmitStepScaffold(
      onBack: () => context.pop(),
      body: Padding(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.xxl.w,
          vertical: AppSpacing.huge.h,
        ),
        child: Column(
          children: [
            Container(
              width: 64.r,
              height: 64.r,
              decoration: BoxDecoration(
                color: AppColors.confidenceMedium.withValues(alpha: 0.12),
                borderRadius: BorderRadius.circular(17),
              ),
              alignment: Alignment.center,
              child: Icon(
                Icons.schedule,
                size: 30.r,
                color: AppColors.confidenceMedium,
              ),
            ),
            AppSpacing.verticalLg,
            Text(
              'This code expired',
              style: context.textTheme.headlineSmall?.copyWith(
                color: context.colorScheme.primary,
              ),
            ),
            AppSpacing.verticalSm,
            Text(
              'Codes are valid for 24 hours. Start over to get a fresh one — it '
              'only takes a moment.',
              textAlign: TextAlign.center,
              style: context.textTheme.bodyMedium?.copyWith(
                color: context.colorScheme.onSurfaceVariant,
                height: 1.5,
              ),
            ),
          ],
        ),
      ),
      footer: [
        AppButton(
          label: 'Start over',
          icon: Icons.refresh,
          onPressed: cubit.startOver,
        ),
        AppButton(
          label: 'Close',
          variant: AppButtonVariant.text,
          onPressed: () => context.pop(),
        ),
      ],
    );
  }
}
