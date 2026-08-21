import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/initials.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_state.dart';
import 'package:raydar_mobile/features/onboarding/widgets/add_sender_sheet.dart';
import 'package:raydar_mobile/features/onboarding/widgets/onboarding_bottom_bar.dart';
import 'package:raydar_mobile/features/onboarding/widgets/onboarding_step_header.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

class OnboardingSendersScreen extends StatelessWidget {
  const OnboardingSendersScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => OnboardingSendersCubit(
        senderRepository: context.read<SenderRepository>(),
        jobRepository: context.read<JobRepository>(),
        jobPoller: sl<JobPoller>(),
      ),
      child: const _OnboardingSendersView(),
    );
  }
}

class _OnboardingSendersView extends StatelessWidget {
  const _OnboardingSendersView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      bottomNavigationBar: const _BottomBar(),
      body: BlocConsumer<OnboardingSendersCubit, OnboardingSendersState>(
        listenWhen: (prev, curr) =>
            prev.status != curr.status ||
            prev.errorMessage != curr.errorMessage,
        listener: (context, state) {
          if (state.status == OnboardingSendersStatus.done) {
            context.go(Routes.onboardingPreferences);
          }
          if (state.errorMessage != null) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
          }
        },
        // Discovery progress ticks every couple seconds while discovering;
        // once a terminal status is reached only status itself (and the
        // lists it gates) should trigger a rebuild of this section.
        buildWhen: (prev, curr) =>
            prev.status != curr.status ||
            prev.candidates != curr.candidates ||
            prev.manualSenders != curr.manualSenders ||
            prev.selectedEmails != curr.selectedEmails ||
            (curr.status == OnboardingSendersStatus.discovering &&
                prev.discoveryProgress != curr.discoveryProgress),
        builder: (context, state) {
          final isDiscovering =
              state.status == OnboardingSendersStatus.discovering;

          return SingleChildScrollView(
            child: SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    SizedBox(height: AppSpacing.lg.h),
                    OnboardingStepHeader(
                      step: 2,
                      onBack: () => context.go(Routes.onboardingEmail),
                    ),
                    AppSpacing.verticalXl,
                    const _Title(),
                    AppSpacing.verticalXxl,
                    if (isDiscovering)
                      _DiscoveringSection(progress: state.discoveryProgress)
                    else ...[
                      _CandidatesSection(
                        candidates: state.candidates,
                        manualSenders: state.manualSenders,
                        selectedEmails: state.selectedEmails,
                      ),
                      AppSpacing.verticalLg,
                      const _AddManuallySection(),
                    ],
                    SizedBox(height: 100.h),
                  ],
                ),
              ),
            ),
          );
        },
      ),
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
  });

  final List<SenderCandidate> candidates;
  final List<CustomSenderEntry> manualSenders;
  final Set<String> selectedEmails;

  @override
  Widget build(BuildContext context) {
    if (candidates.isEmpty && manualSenders.isEmpty) {
      return const TintedCallout(
        message:
            "We couldn't find any senders in your inbox. Add yours "
            'manually below.',
      );
    }
    final cubit = context.read<OnboardingSendersCubit>();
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
    final cubit = context.read<OnboardingSendersCubit>();
    return Center(
      child: TextButton.icon(
        onPressed: () async {
          final result = await showAddSenderSheet(context);
          if (result != null) {
            cubit.addManualSender(result.name, result.email);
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

class _Title extends StatelessWidget {
  const _Title();

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Text(
          'Choose which senders to track',
          style: context.textTheme.headlineMedium?.copyWith(
            fontWeight: FontWeight.w700,
            color: context.colorScheme.primary,
          ),
          textAlign: TextAlign.center,
        ),
        SizedBox(height: AppSpacing.sm.h),
        Text(
          'Tick the ones you bank with. We only read who emailed you, never '
          'what they said.',
          style: context.textTheme.bodyMedium?.copyWith(
            color: context.colorScheme.onSurfaceVariant,
          ),
          textAlign: TextAlign.center,
        ),
      ],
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

class _BottomBar extends StatelessWidget {
  const _BottomBar();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return BlocBuilder<OnboardingSendersCubit, OnboardingSendersState>(
      buildWhen: (prev, curr) =>
          prev.totalSelected != curr.totalSelected ||
          prev.status != curr.status,
      builder: (context, state) {
        final cubit = context.read<OnboardingSendersCubit>();
        final isSubmitting = state.status == OnboardingSendersStatus.submitting;
        final isDiscovering =
            state.status == OnboardingSendersStatus.discovering;
        return OnboardingBottomBar(
          child: Row(
            children: [
              TextButton(
                onPressed: isSubmitting ? null : cubit.skip,
                child: Text(
                  'Skip for now',
                  style: context.textTheme.bodyMedium?.copyWith(
                    color: colors.onSurfaceVariant,
                  ),
                ),
              ),
              const Spacer(),
              AppButton(
                label: state.totalSelected > 0
                    ? 'Continue (${state.totalSelected} selected)'
                    : 'Continue',
                isLoading: isSubmitting,
                onPressed: isSubmitting || isDiscovering ? null : cubit.proceed,
              ),
            ],
          ),
        );
      },
    );
  }
}
