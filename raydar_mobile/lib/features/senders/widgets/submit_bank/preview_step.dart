import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:flutter_widget_from_html_core/flutter_widget_from_html_core.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/date_formatter.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';
import 'package:raydar_mobile/core/models/models.dart';

/// Redacted preview + confirm / cancel.
class PreviewStep extends StatelessWidget {
  const PreviewStep({required this.state, super.key});

  final SubmitBankState state;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final cubit = context.read<SubmitBankCubit>();
    final email = state.submission?.latestEmail;
    final count = email?.redactionMetadata.totalRedactions ?? 0;

    return SubmitStepScaffold(
      title: 'Review redacted sample',
      onBack: () => context.pop(),
      body: Padding(
        padding: submitPad(context),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            _RedactionBadge(count: count),
            AppSpacing.verticalLg,
            _EmailCard(email: email),
            AppSpacing.verticalLg,
            Text(
              'We keep the structure (labels, layout and wording) so we can '
              'build a parser. Everything personal is gone.',
              style: context.textTheme.bodySmall?.copyWith(
                color: colors.onSurfaceVariant,
                height: 1.5,
              ),
            ),
          ],
        ),
      ),
      footer: [
        AppButton(
          label: 'Confirm & submit',
          isLoading: state.status == SubmitBankStatus.confirming,
          onPressed: cubit.confirm,
        ),
        AppButton(
          label: 'Cancel',
          variant: AppButtonVariant.text,
          isLoading: state.isDiscarding,
          onPressed: () async {
            final confirmed = await showConfirmationSheet(
              context: context,
              icon: Icons.delete_outline,
              title: 'Cancel submission?',
              message:
                  'This removes your forwarded email and stops the submission. '
                  'You can start a new one anytime.',
              confirmLabel: 'Cancel submission',
              cancelLabel: 'Keep reviewing',
            );
            if (!confirmed || !context.mounted) return;
            // Pop is driven by BlocListener on SubmitBankStatus.discarded.
            await cubit.discard();
          },
        ),
      ],
    );
  }
}

class _RedactionBadge extends StatelessWidget {
  const _RedactionBadge({required this.count});

  final int count;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.md.w,
        vertical: AppSpacing.md.h,
      ),
      decoration: BoxDecoration(
        color: AppColors.confidenceHigh.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(10),
      ),
      child: Row(
        children: [
          Icon(
            Icons.content_cut_outlined,
            size: 18.r,
            color: AppColors.confidenceHigh,
          ),
          AppSpacing.horizontalSm,
          Expanded(
            child: Text.rich(
              TextSpan(
                children: [
                  TextSpan(
                    text: 'Personal info removed',
                    style: context.textTheme.bodySmall?.copyWith(
                      color: context.colorScheme.onSurface,
                    ),
                  ),
                  if (count > 0)
                    TextSpan(
                      text: '  ·  $count item${count == 1 ? '' : 's'} redacted',
                      style: context.textTheme.bodySmall?.copyWith(
                        color: AppColors.confidenceHigh,
                      ),
                    ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _MetaRow extends StatelessWidget {
  const _MetaRow({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Padding(
      padding: EdgeInsets.only(bottom: AppSpacing.sm.h),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 56.w,
            child: Text(
              label,
              style: context.textTheme.bodySmall?.copyWith(
                color: colors.onSurfaceVariant,
              ),
            ),
          ),
          Expanded(
            child: Text(
              value,
              style: context.textTheme.bodySmall?.copyWith(
                color: colors.primary,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _EmailCard extends StatelessWidget {
  const _EmailCard({required this.email});

  final TemplateSubmissionEmail? email;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Container(
      width: double.infinity,
      decoration: BoxDecoration(
        color: colors.surfaceContainerLow,
        borderRadius: BorderRadius.circular(12),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: EdgeInsets.all(AppSpacing.lg.w),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if ((email?.bankEmail ?? '').isNotEmpty)
                  _MetaRow(label: 'From', value: email!.bankEmail!),
                if ((email?.subject ?? '').isNotEmpty)
                  _MetaRow(label: 'Subject', value: email!.subject),
                if (email?.receivedAt != null)
                  _MetaRow(
                    label: 'Date',
                    value: formatEmailDate(email!.receivedAt!),
                  ),
              ],
            ),
          ),
          Container(height: 1, color: colors.primary.withValues(alpha: 0.08)),
          Padding(
            padding: EdgeInsets.all(AppSpacing.lg.w),
            child: (email?.body ?? '').isEmpty
                ? Text(
                    'No preview available.',
                    style: context.textTheme.bodySmall?.copyWith(
                      color: colors.onSurface,
                      height: 1.7,
                    ),
                  )
                : HtmlWidget(
                    email!.body,
                    textStyle: context.textTheme.bodySmall?.copyWith(
                      color: colors.onSurface,
                      height: 1.6,
                    ),
                    // Body is sanitized server-side; these are defense in depth.
                    // Drop every <img> so no remote tracking pixels load.
                    customWidgetBuilder: (element) => element.localName == 'img'
                        ? const SizedBox.shrink()
                        : null,
                    // Never navigate away when a link is tapped.
                    onTapUrl: (_) async => true,
                  ),
          ),
        ],
      ),
    );
  }
}
