import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_state.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/onboarding/widgets/custom_sender_section.dart';
import 'package:raydar_mobile/features/onboarding/widgets/step_indicator.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

class OnboardingSendersScreen extends StatelessWidget {
  const OnboardingSendersScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => OnboardingSendersCubit(
        senderRepository: context.read<SenderRepository>(),
        onboardingRepository: context.read<OnboardingRepository>(),
        authCubit: context.read<AuthCubit>(),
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
            context.go(Routes.home);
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
                    SizedBox(height: AppSpacing.lg.h),
                    _Header(onBack: () => context.go(Routes.onboarding)),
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
                    AppSpacing.verticalXl,
                    const CustomSenderSection(),
                    if (state.customSenders.isNotEmpty) ...[
                      AppSpacing.verticalLg,
                      _CustomSenderChips(senders: state.customSenders),
                    ],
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

class _Header extends StatelessWidget {
  const _Header({required this.onBack});

  final VoidCallback onBack;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        GestureDetector(
          onTap: onBack,
          child: Icon(Icons.arrow_back, color: context.colorScheme.onSurface),
        ),
        const Spacer(),
        const StepIndicator(current: 2, total: 4),
        const Spacer(),
        SizedBox(width: AppSpacing.xl.w), // Balance the back arrow
      ],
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
            cubit.selectRegion(value);
          case Cleared():
            cubit.clearRegion();
          case null:
            break;
        }
      },
    );
  }
}

class _CustomSenderChips extends StatelessWidget {
  const _CustomSenderChips({required this.senders});

  final List<CustomSenderEntry> senders;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Wrap(
      spacing: AppSpacing.sm.w,
      runSpacing: AppSpacing.sm.h,
      children: [
        for (var i = 0; i < senders.length; i++)
          Chip(
            label: Text(
              senders[i].providerName,
              style: context.textTheme.labelMedium?.copyWith(
                color: colors.onSurface,
              ),
            ),
            deleteIcon: Icon(Icons.close, size: 16.r),
            onDeleted: () =>
                context.read<OnboardingSendersCubit>().removeCustomSender(i),
            backgroundColor: colors.surfaceContainerLow,
            side: BorderSide.none,
          ),
      ],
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

        return Container(
          padding: EdgeInsets.symmetric(
            horizontal: AppSpacing.xl.w,
            vertical: AppSpacing.lg.h,
          ),
          decoration: BoxDecoration(
            color: colors.surface,
            border: Border(
              top: BorderSide(
                color: colors.outlineVariant.withValues(alpha: 0.15),
              ),
            ),
          ),
          child: SafeArea(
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
          ),
        );
      },
    );
  }
}
