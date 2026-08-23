import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/initials.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/discover_senders_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/discover_senders_state.dart';
import 'package:raydar_mobile/features/senders/widgets/add_sender_sheet.dart';

/// Shared between onboarding and the settings "Add Banks" entry: everything
/// between the screen's title and its bottom bar.
class DiscoverSendersBody extends StatelessWidget {
  const DiscoverSendersBody({super.key, required this.state});

  final DiscoverSendersState state;

  @override
  Widget build(BuildContext context) {
    final isDiscovering = state.status == DiscoverSendersStatus.discovering;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (state.isCoolingDown())
          Padding(
            padding: EdgeInsets.only(bottom: AppSpacing.lg.h),
            child: const InfoBanner(
              message:
                  'Inbox scans are limited so they stay fast. Your last '
                  'results are still here.',
            ),
          ),
        if (isDiscovering)
          _DiscoveringSection(progress: state.discoveryProgress)
        else ...[
          _CandidatesSection(
            candidates: state.candidates,
            manualSenders: state.manualSenders,
            selectedEmails: state.selectedEmails,
            hasScanned: state.lastDiscoveredAt != null,
          ),
          AppSpacing.verticalLg,
          const _AddManuallySection(),
        ],
      ],
    );
  }
}

class _DiscoveringSection extends StatelessWidget {
  const _DiscoveringSection({required this.progress});

  final int progress;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        AppSpacing.verticalXxl,
        Center(child: RadarSweep(size: RadarSweep.defaultSize.r)),
        AppSpacing.verticalXl,
        InlineProgressIndicator(message: 'Scanning your inbox... $progress%'),
      ],
    );
  }
}

class _CandidatesSection extends StatelessWidget {
  const _CandidatesSection({
    required this.candidates,
    required this.manualSenders,
    required this.selectedEmails,
    required this.hasScanned,
  });

  final List<SenderCandidate> candidates;
  final List<CustomSenderEntry> manualSenders;
  final Set<String> selectedEmails;

  /// False before the first scan ever completes.
  final bool hasScanned;

  @override
  Widget build(BuildContext context) {
    if (candidates.isEmpty && manualSenders.isEmpty) {
      if (!hasScanned) return const SizedBox.shrink();
      return const TintedCallout(
        message:
            "We couldn't find any senders in your inbox. Add yours "
            'manually below.',
      );
    }
    final cubit = context.read<DiscoverSendersCubit>();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final candidate in candidates)
          Padding(
            padding: EdgeInsets.only(bottom: AppSpacing.sm.h),
            child: _CandidateRow(
              candidate: candidate,
              isSelected: selectedEmails.contains(candidate.email),
              onTap: () => cubit.toggleCandidate(candidate.email),
            ),
          ),
        for (final (i, entry) in manualSenders.indexed)
          Padding(
            padding: EdgeInsets.only(bottom: AppSpacing.sm.h),
            child: _ManualSenderRow(
              entry: entry,
              onRemove: () => cubit.removeManualSender(i),
            ),
          ),
      ],
    );
  }
}

class _AddManuallySection extends StatelessWidget {
  const _AddManuallySection();

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<DiscoverSendersCubit>();
    return Center(
      child: TextButton.icon(
        onPressed: () async {
          final result = await showAddSenderSheet(context);
          if (result == null) return;
          final added = cubit.addManualSender(result.name, result.email);
          if (!added && context.mounted) {
            ScaffoldMessenger.of(context).showSnackBar(
              const SnackBar(content: Text("That sender's already added.")),
            );
          }
        },
        icon: Icon(Icons.add, size: 18.r, color: AppColors.accentBlue),
        label: Text(
          'Add one manually',
          style: context.textTheme.bodyMedium?.copyWith(
            color: AppColors.accentBlue,
          ),
        ),
      ),
    );
  }
}

class _CandidateRow extends StatelessWidget {
  const _CandidateRow({
    required this.candidate,
    required this.isSelected,
    required this.onTap,
  });

  final SenderCandidate candidate;
  final bool isSelected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Semantics(
      checked: isSelected,
      button: true,
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(12.r),
        child: AppCard(
          padding: EdgeInsets.all(AppSpacing.md.r),
          borderRadius: BorderRadius.circular(12.r),
          border: Border.all(
            color: isSelected
                ? AppColors.accentBlue
                : colors.outlineVariant.withValues(alpha: 0.15),
            width: isSelected ? 2 : 1,
          ),
          child: Row(
            children: [
              Container(
                width: 40.r,
                height: 40.r,
                alignment: Alignment.center,
                decoration: BoxDecoration(
                  color: colors.surfaceContainerHigh,
                  borderRadius: BorderRadius.circular(8.r),
                ),
                child: Text(
                  extractInitials(candidate.displayName),
                  style: text.labelSmall?.copyWith(
                    color: colors.onSurfaceVariant,
                  ),
                ),
              ),
              AppSpacing.horizontalMd,
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Flexible(
                          child: Text(
                            candidate.displayName,
                            style: text.bodyMedium?.copyWith(
                              color: colors.onSurface,
                            ),
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                        if (candidate.isCovered) ...[
                          AppSpacing.horizontalSm,
                          Pill(
                            label: 'Covered',
                            backgroundColor: colors.tertiaryContainer,
                            labelStyle: text.labelSmall?.copyWith(
                              color: colors.onTertiaryContainer,
                              fontWeight: FontWeight.w600,
                            ),
                            padding: EdgeInsets.symmetric(
                              horizontal: AppSpacing.sm.w,
                              vertical: 2.h,
                            ),
                          ),
                        ],
                      ],
                    ),
                    Text(
                      '${candidate.email} · ${candidate.count} emails',
                      style: text.labelSmall?.copyWith(
                        color: colors.onSurfaceVariant,
                        fontWeight: FontWeight.w400,
                      ),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ],
                ),
              ),
              AppSpacing.horizontalSm,
              Container(
                width: 20.r,
                height: 20.r,
                decoration: BoxDecoration(
                  color: isSelected ? AppColors.accentBlue : Colors.transparent,
                  shape: BoxShape.circle,
                  border: isSelected
                      ? null
                      : Border.all(
                          color: colors.onSurfaceVariant.withValues(alpha: 0.4),
                        ),
                ),
                child: isSelected
                    ? Icon(Icons.check, color: colors.onPrimary, size: 14.r)
                    : null,
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _ManualSenderRow extends StatelessWidget {
  const _ManualSenderRow({required this.entry, required this.onRemove});

  final CustomSenderEntry entry;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return AppCard(
      padding: EdgeInsets.all(AppSpacing.md.r),
      borderRadius: BorderRadius.circular(12.r),
      border: Border.all(color: AppColors.accentBlue, width: 2),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  entry.providerName,
                  style: text.bodyMedium?.copyWith(color: colors.onSurface),
                ),
                Text(
                  entry.emailPattern,
                  style: text.labelSmall?.copyWith(
                    color: colors.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
          IconButton(
            onPressed: onRemove,
            icon: Icon(
              Icons.close,
              size: 18.r,
              color: colors.onSurfaceVariant.withValues(alpha: 0.6),
            ),
            visualDensity: VisualDensity.compact,
            padding: EdgeInsets.zero,
            constraints: const BoxConstraints(),
          ),
        ],
      ),
    );
  }
}
