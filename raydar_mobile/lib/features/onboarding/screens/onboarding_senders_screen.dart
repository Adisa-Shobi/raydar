import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/onboarding/widgets/onboarding_bottom_bar.dart';
import 'package:raydar_mobile/features/onboarding/widgets/onboarding_step_header.dart';
import 'package:raydar_mobile/features/senders/cubit/discover_senders_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/discover_senders_state.dart';
import 'package:raydar_mobile/features/senders/data/discovery_cache_store.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/features/senders/widgets/discover_senders_body.dart';

class OnboardingSendersScreen extends StatelessWidget {
  const OnboardingSendersScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => DiscoverSendersCubit(
        senderRepository: context.read<SenderRepository>(),
        jobRepository: context.read<JobRepository>(),
        jobPoller: sl<JobPoller>(),
        cacheStore: sl<DiscoveryCacheStore>(),
        autoDiscover: true,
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
      body: BlocConsumer<DiscoverSendersCubit, DiscoverSendersState>(
        listenWhen: (prev, curr) =>
            prev.status != curr.status ||
            prev.errorMessage != curr.errorMessage,
        listener: (context, state) {
          if (state.status == DiscoverSendersStatus.done) {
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
            (curr.status == DiscoverSendersStatus.discovering &&
                prev.discoveryProgress != curr.discoveryProgress),
        builder: (context, state) {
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
                    DiscoverSendersBody(state: state),
                    AppSpacing.verticalXxl,
                    const _ShortcutHint(),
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

class _ShortcutHint extends StatelessWidget {
  const _ShortcutHint();

  @override
  Widget build(BuildContext context) {
    return Text(
      'You can also log a spend anytime from the Shortcuts app — no need '
      'to open Raydar. Find it later in Settings.',
      textAlign: TextAlign.center,
      style: context.textTheme.bodySmall?.copyWith(
        color: context.colorScheme.onSurfaceVariant,
      ),
    );
  }
}

class _BottomBar extends StatelessWidget {
  const _BottomBar();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return BlocBuilder<DiscoverSendersCubit, DiscoverSendersState>(
      buildWhen: (prev, curr) =>
          prev.totalSelected != curr.totalSelected ||
          prev.status != curr.status,
      builder: (context, state) {
        final cubit = context.read<DiscoverSendersCubit>();
        final isDiscovering = state.status == DiscoverSendersStatus.discovering;
        return OnboardingBottomBar(
          child: Row(
            children: [
              TextButton(
                onPressed: state.isSubmitting ? null : cubit.skip,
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
                isLoading: state.isSubmitting,
                onPressed: state.isSubmitting || isDiscovering
                    ? null
                    : cubit.proceed,
              ),
            ],
          ),
        );
      },
    );
  }
}
