import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags_service.dart';
import 'package:raydar_mobile/core/feature_flags/flag.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/template_library_cubit.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/features/senders/cubit/template_library_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

class TemplateLibraryScreen extends StatelessWidget {
  const TemplateLibraryScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => TemplateLibraryCubit(
        repository: context.read<SenderRepository>(),
        jobRepository: context.read<JobRepository>(),
        appEventBus: sl<AppEventBus>(),
        jobPoller: sl<JobPoller>(),
      ),
      child: const _TemplateLibraryView(),
    );
  }
}

class _TemplateLibraryView extends StatelessWidget {
  const _TemplateLibraryView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Add a Bank',
      showBackButton: true,
      bottomNavigationBar: const _ImportBar(),
      body: BlocConsumer<TemplateLibraryCubit, TemplateLibraryState>(
        listenWhen: (prev, curr) =>
            prev.status != curr.status ||
            prev.errorMessage != curr.errorMessage,
        listener: (context, state) {
          if (state.status == TemplateLibraryStatus.success) {
            context.pop(true);
            return;
          }
          if (state.status != TemplateLibraryStatus.scanFailed &&
              state.errorMessage != null) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
          }
        },
        builder: (context, state) {
          final isScanning = state.status == TemplateLibraryStatus.scanning;

          return SingleChildScrollView(
            padding: EdgeInsets.symmetric(
              horizontal: AppSpacing.xl.w,
              vertical: AppSpacing.lg.h,
            ),
            child: Column(
              children: [
                if (state.status == TemplateLibraryStatus.scanFailed) ...[
                  const ErrorBanner(
                    message:
                        "Banks added, but we couldn't finish scanning your "
                        'inbox. You can retry the scan from Settings.',
                  ),
                  SizedBox(height: AppSpacing.lg.h),
                ],
                if (isScanning) ...[
                  LinearStatusIndicator(
                    title: 'Scanning inbox...',
                    subtitle:
                        'Processed ${state.scanProcessedMessages} messages',
                    progress: state.scanProgress / 100.0,
                    disclaimer:
                        'You can safely leave this screen. Scanning will continue in the background.',
                  ),
                  AppSpacing.verticalLg,
                ],
                AppTextField(
                  hint: 'Search banks...',
                  prefixIcon: const Icon(Icons.search),
                  onChanged: context
                      .read<TemplateLibraryCubit>()
                      .updateSearchQuery,
                ),
                if (state.regions.isNotEmpty) ...[
                  SizedBox(height: AppSpacing.md.h),
                  Align(
                    alignment: Alignment.center,
                    child: _RegionChip(state: state),
                  ),
                ],
                SizedBox(height: AppSpacing.lg.h),
                TemplateGrid(
                  templates: state.filteredTemplates,
                  selectedIds: state.selectedTemplateIds,
                  onToggle: context.read<TemplateLibraryCubit>().toggleTemplate,
                  isLoading: state.isLoadingTemplates,
                ),
                if (sl<FeatureFlagsService>().isEnabled(
                  Flag.submitNewBank,
                )) ...[
                  SizedBox(height: AppSpacing.lg.h),
                  const _ContributeBankCta(),
                ],
                SizedBox(height: 100.h),
              ],
            ),
          );
        },
      ),
    );
  }
}

class _RegionChip extends StatelessWidget {
  const _RegionChip({required this.state});

  final TemplateLibraryState state;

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
        final cubit = context.read<TemplateLibraryCubit>();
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

/// "Can't find your bank?" entry point into the submit-a-bank flow.
class _ContributeBankCta extends StatelessWidget {
  const _ContributeBankCta();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return InkWell(
      onTap: () => context.push(SettingsRoutes.submitBank),
      borderRadius: BorderRadius.circular(16),
      child: Container(
        padding: EdgeInsets.all(AppSpacing.lg.w),
        decoration: BoxDecoration(
          color: colors.surfaceContainerLowest,
          borderRadius: BorderRadius.circular(16),
          border: Border.all(
            color: colors.outlineVariant.withValues(alpha: 0.15),
          ),
        ),
        child: Row(
          children: [
            Container(
              width: 40.r,
              height: 40.r,
              decoration: BoxDecoration(
                color: colors.surfaceContainerHigh,
                borderRadius: BorderRadius.circular(10),
              ),
              alignment: Alignment.center,
              child: Icon(
                Icons.account_balance_outlined,
                size: 20.r,
                color: colors.primary,
              ),
            ),
            AppSpacing.horizontalMd,
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    "Can't find your bank?",
                    style: context.textTheme.bodyMedium?.copyWith(
                      color: colors.onSurface,
                    ),
                  ),
                  AppSpacing.verticalXs,
                  Text(
                    'Help us add it',
                    style: context.textTheme.bodySmall?.copyWith(
                      color: colors.onSurfaceVariant,
                    ),
                  ),
                ],
              ),
            ),
            Icon(
              Icons.arrow_forward,
              size: 20.r,
              color: colors.onSurfaceVariant,
            ),
          ],
        ),
      ),
    );
  }
}

class _ImportBar extends StatelessWidget {
  const _ImportBar();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return BlocBuilder<TemplateLibraryCubit, TemplateLibraryState>(
      buildWhen: (prev, curr) =>
          prev.selectedTemplateIds.length != curr.selectedTemplateIds.length ||
          prev.status != curr.status,
      builder: (context, state) {
        final count = state.selectedTemplateIds.length;
        final isImporting =
            state.status == TemplateLibraryStatus.importing ||
            state.status == TemplateLibraryStatus.scanning;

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
            child: SizedBox(
              width: double.infinity,
              child: AppButton(
                label: state.status == TemplateLibraryStatus.scanning
                    ? 'Scanning Inbox...'
                    : (count > 0 ? 'Add ($count) Banks' : 'Add Banks'),
                isLoading: isImporting,
                onPressed: count > 0 && !isImporting
                    ? context.read<TemplateLibraryCubit>().importSelected
                    : null,
              ),
            ),
          ),
        );
      },
    );
  }
}
