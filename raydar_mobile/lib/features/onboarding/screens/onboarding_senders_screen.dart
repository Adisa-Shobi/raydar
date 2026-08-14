import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_state.dart';
import 'package:raydar_mobile/features/onboarding/widgets/custom_sender_section.dart';
import 'package:raydar_mobile/features/onboarding/widgets/onboarding_bottom_bar.dart';
import 'package:raydar_mobile/features/onboarding/widgets/step_indicator.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

class OnboardingSendersScreen extends StatelessWidget {
  const OnboardingSendersScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => OnboardingSendersCubit(
        senderRepository: context.read<SenderRepository>(),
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
            context.go(Routes.onboardingEmail);
          }
          if (state.errorMessage != null) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
          }
        },
        builder: (context, state) {
          return SingleChildScrollView(
            child: SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    SizedBox(height: AppSpacing.xxl.h),
                    const Center(child: StepIndicator(current: 1, total: 4)),
                    AppSpacing.verticalXl,
                    _Title(),
                    AppSpacing.verticalXl,
                    if (state.regions.isNotEmpty) ...[
                      Center(child: _RegionChip(state: state)),
                      AppSpacing.verticalLg,
                    ],
                    TemplateGrid(
                      templates: state.templates,
                      selectedIds: state.selectedTemplateIds,
                      onToggle: context
                          .read<OnboardingSendersCubit>()
                          .toggleTemplate,
                      isLoading: state.isLoadingTemplates,
                    ),
                    AppSpacing.verticalLg,
                    const CustomSenderSection(),
                    AppSpacing.verticalXxl,
                    const InfoBanner(
                      message:
                          "Don't see your bank? Don't worry, you can request it or add it later in settings.",
                    ),
                    // Extra bottom padding for scroll clearance above bottom bar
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
  @override
  Widget build(BuildContext context) {
    return Text(
      'Which financial services\nsend you emails?',
      style: context.textTheme.headlineMedium?.copyWith(
        fontWeight: FontWeight.w700,
        color: context.colorScheme.primary,
      ),
      textAlign: TextAlign.center,
    );
  }
}

class _RegionChip extends StatelessWidget {
  const _RegionChip({required this.state});

  final OnboardingSendersState state;

  @override
  Widget build(BuildContext context) {
    final selectedName = state.regions
        .where((r) => r.code == state.selectedRegion)
        .map((r) => r.name)
        .firstOrNull;

    return SelectorChip(
      label: selectedName ?? 'All Regions',
      onTap: () async {
        final result = await showSelectionSheet<String>(
          context: context,
          title: 'Select Region',
          subtitle: 'Choose a region to see local financial services',
          items: state.regions
              .map((r) => SelectionItem(value: r.code, label: r.name))
              .toList(),
          selectedValue: state.selectedRegion,
          clearLabel: 'All Regions',
        );
        if (!context.mounted) return;
        final cubit = context.read<OnboardingSendersCubit>();
        switch (result) {
          case Selected(:final value):
            unawaited(cubit.selectRegion(value));
          case Cleared():
            unawaited(cubit.clearRegion());
          case null:
            break;
        }
      },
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
                onPressed: isSubmitting ? null : cubit.proceed,
              ),
            ],
          ),
        );
      },
    );
  }
}
