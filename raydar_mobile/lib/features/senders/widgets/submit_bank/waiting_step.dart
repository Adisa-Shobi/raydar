import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';

/// Watching for the forwarded email — radar pulse + soft messaging.
class WaitingStep extends StatelessWidget {
  const WaitingStep({required this.state, super.key});

  final SubmitBankState state;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final cubit = context.read<SubmitBankCubit>();
    final still = state.pollTimedOut;

    return SubmitStepScaffold(
      onBack: () => context.pop(),
      body: Padding(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.xxl.w,
          vertical: AppSpacing.huge.h,
        ),
        child: Column(
          children: [
            RadarSweep(size: 208.r),
            AppSpacing.verticalXxl,
            Text(
              still ? 'Still watching…' : 'Watching for your email…',
              style: context.textTheme.titleLarge?.copyWith(
                color: colors.primary,
              ),
              textAlign: TextAlign.center,
            ),
            AppSpacing.verticalSm,
            Text(
              still
                  ? "It's taking a bit longer than usual. We'll show it here "
                        'as soon as it arrives. You can leave and check back in Requested Banks.'
                  : "We'll detect your forwarded email from ${state.submission?.bankName ?? 'your bank'} "
                        'automatically. This usually takes under a minute.',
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
        if (still)
          AppButton(
            label: 'Check in Requested Banks',
            variant: AppButtonVariant.tonal,
            icon: Icons.list_alt_outlined,
            onPressed: () => goToMySubmissions(context),
          ),
        // Close leaves the submission watching (resumable from Requested Banks).
        // Cancelling is destructive, so it sits behind a confirmation sheet.
        AppButton(
          label: 'Close',
          variant: AppButtonVariant.text,
          onPressed: () => context.pop(),
        ),
        TextButton(
          onPressed: () => _confirmCancel(context, cubit),
          child: Text(
            'Cancel submission',
            style: context.textTheme.bodySmall?.copyWith(
              color: colors.error.withValues(alpha: 0.7),
            ),
          ),
        ),
      ],
    );
  }

  Future<void> _confirmCancel(
    BuildContext context,
    SubmitBankCubit cubit,
  ) async {
    final confirmed = await showConfirmationSheet(
      context: context,
      icon: Icons.delete_outline,
      title: 'Cancel submission?',
      message:
          'Your code stops working and this submission is removed. '
          'You can always start a new one later.',
      confirmLabel: 'Cancel submission',
      cancelLabel: 'Keep watching',
    );
    if (!confirmed || !context.mounted) return;
    await cubit.discard();
    if (context.mounted) context.pop();
  }
}
