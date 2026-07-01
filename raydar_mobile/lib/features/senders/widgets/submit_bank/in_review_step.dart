import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/date_formatter.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';

class InReviewStep extends StatelessWidget {
  const InReviewStep({required this.state, super.key});

  final SubmitBankState state;

  @override
  Widget build(BuildContext context) {
    final submission = state.submission;

    return SubmitStepScaffold(
      title: 'In Review',
      onBack: () => context.pop(),
      body: Padding(
        padding: submitPad(context),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Center(child: submitIconTile(context, Icons.pending_outlined)),
            SizedBox(height: AppSpacing.xl.h),
            Center(child: submitHeading(context, 'Submission in review')),
            SizedBox(height: AppSpacing.md.h),
            submitIntro(
              context,
              "Our team is reviewing your bank template. We'll let you know once it's been processed.",
            ),
            if (submission != null) ...[
              SizedBox(height: AppSpacing.xxl.h),
              _SubmissionDetails(submission: submission),
            ],
          ],
        ),
      ),
      footer: [AppButton(label: 'Done', onPressed: () => context.pop())],
    );
  }
}

class _SubmissionDetails extends StatelessWidget {
  const _SubmissionDetails({required this.submission});

  final TemplateSubmission submission;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Container(
      padding: EdgeInsets.all(AppSpacing.lg.r),
      decoration: BoxDecoration(
        color: colors.surfaceContainerLow,
        borderRadius: BorderRadius.circular(AppSpacing.md.r),
      ),
      child: Column(
        children: [
          _DetailRow(label: 'Bank', value: submission.bankName),
          Divider(height: AppSpacing.xl.h, color: colors.outlineVariant),
          _DetailRow(
            label: 'Type',
            value: submission.transactionType.capitalized,
          ),
          Divider(height: AppSpacing.xl.h, color: colors.outlineVariant),
          _DetailRow(
            label: 'Submitted',
            value: relativeTime(submission.submittedAt),
          ),
        ],
      ),
    );
  }
}

class _DetailRow extends StatelessWidget {
  const _DetailRow({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Row(
      mainAxisAlignment: MainAxisAlignment.spaceBetween,
      children: [
        Text(
          label,
          style: text.bodySmall?.copyWith(color: colors.onSurfaceVariant),
        ),
        Text(
          value,
          style: text.bodySmall?.copyWith(
            color: colors.onSurface,
            fontWeight: FontWeight.w500,
          ),
        ),
      ],
    );
  }
}
