import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/date_formatter.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/my_submissions_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/my_submissions_state.dart';
import 'package:raydar_mobile/features/senders/data/template_submission_repository.dart';
import 'package:raydar_mobile/features/senders/widgets/submission_status_chip.dart';

/// Lists the user's bank template submissions and their statuses. This is the
/// source of truth — refetched on every entry so forwards that arrived while
/// the app was closed show up.
class MySubmissionsScreen extends StatelessWidget {
  const MySubmissionsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => MySubmissionsCubit(
        repository: context.read<TemplateSubmissionRepository>(),
      )..load(),
      child: const _MySubmissionsView(),
    );
  }
}

class _MySubmissionsView extends StatelessWidget {
  const _MySubmissionsView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'My Submissions',
      showBackButton: true,
      body: BlocBuilder<MySubmissionsCubit, MySubmissionsState>(
        builder: (context, state) {
          final cubit = context.read<MySubmissionsCubit>();

          if (state.status == MySubmissionsStatus.loading &&
              state.submissions.isEmpty) {
            return const Center(child: CircularProgressIndicator());
          }

          if (state.status == MySubmissionsStatus.failure &&
              state.submissions.isEmpty) {
            return StatusMessage(
              icon: Icons.cloud_off_outlined,
              title: 'Something went wrong',
              subtitle: state.errorMessage ?? 'Could not load your submissions',
              actionLabel: 'Try again',
              onAction: cubit.load,
              actionVariant: AppButtonVariant.outlined,
            );
          }

          if (state.submissions.isEmpty) {
            return StatusMessage(
              icon: Icons.inbox_outlined,
              title: 'No submissions yet',
              subtitle:
                  "When you submit a bank we don't support yet, it shows up "
                  'here so you can track its status.',
            );
          }

          return PullToRefresh(
            onRefresh: cubit.refresh,
            child: ListView.separated(
              // Split with the tile's own horizontal padding so the hover/press
              // highlight is inset from its content (pill not flush to the edge).
              padding: EdgeInsets.symmetric(
                horizontal: AppSpacing.md.w,
                vertical: AppSpacing.sm.h,
              ),
              itemCount: state.submissions.length,
              separatorBuilder: (_, _) => AppSpacing.verticalXs,
              itemBuilder: (context, index) {
                final submission = state.submissions[index];
                return _SubmissionTile(
                  submission: submission,
                  onTap: submission.isResumable
                      ? () async {
                          await context.push(
                            Routes.submitBank,
                            extra: submission,
                          );
                          if (context.mounted) cubit.refresh();
                        }
                      : null,
                );
              },
            ),
          );
        },
      ),
    );
  }
}

class _SubmissionTile extends StatelessWidget {
  const _SubmissionTile({required this.submission, this.onTap});

  final TemplateSubmission submission;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final txLabel = submission.transactionType.capitalized;
    final isExpired =
        submission.status == SubmissionStatus.awaitingForward &&
        submission.isTokenExpired;

    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(12),
      child: Padding(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.md.w,
          vertical: AppSpacing.md.h,
        ),
        child: Row(
          children: [
            Container(
              width: 42.r,
              height: 42.r,
              decoration: BoxDecoration(
                color: colors.surfaceContainerHigh,
                borderRadius: BorderRadius.circular(11),
              ),
              alignment: Alignment.center,
              child: Icon(
                Icons.account_balance_outlined,
                size: 20.r,
                color: colors.onSurfaceVariant,
              ),
            ),
            AppSpacing.horizontalMd,
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    submission.bankName,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.textTheme.bodyMedium?.copyWith(
                      color: colors.onSurface,
                    ),
                  ),
                  AppSpacing.verticalXs,
                  Text(
                    '$txLabel · ${relativeTime(submission.submittedAt)}',
                    style: context.textTheme.bodySmall?.copyWith(
                      color: colors.onSurfaceVariant,
                    ),
                  ),
                  if (submission.status == SubmissionStatus.rejected &&
                      submission.rejectionReason != null) ...[
                    AppSpacing.verticalXs,
                    Text(
                      _rejectionDisplay(submission.rejectionReason!),
                      maxLines: 3,
                      overflow: TextOverflow.ellipsis,
                      style: context.textTheme.bodySmall?.copyWith(
                        color: colors.error,
                      ),
                    ),
                  ],
                ],
              ),
            ),
            AppSpacing.horizontalSm,
            SubmissionStatusChip(
              status: submission.status,
              rawStatus: submission.rawStatus,
              isExpired: isExpired,
            ),
          ],
        ),
      ),
    );
  }
}

/// Maps internal-prefixed rejection reasons to user-facing copy.
/// System dedup rejections start with "TEMPLATE_ALREADY_COVERED:"; everything
/// else is admin-authored and shown as-is.
String _rejectionDisplay(String reason) {
  if (reason.startsWith(submissionRejectedAlreadyCovered)) {
    return 'A template for this sender already exists.';
  }
  return reason;
}
