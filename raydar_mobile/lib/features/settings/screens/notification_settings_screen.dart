import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/features/settings/cubit/notification_settings_cubit.dart';
import 'package:raydar_mobile/features/settings/cubit/notification_settings_state.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';
import 'package:raydar_mobile/features/settings/widgets/notification_toggle_tile.dart';
import 'package:raydar_mobile/features/settings/widgets/threshold_input.dart';
import 'package:raydar_mobile/core/widgets/feature_gate.dart';

class NotificationSettingsScreen extends StatelessWidget {
  const NotificationSettingsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => NotificationSettingsCubit(
        repository: context.read<SettingsRepository>(),
      )..loadSettings(),
      child: const _NotificationSettingsView(),
    );
  }
}

class _NotificationSettingsView extends StatelessWidget {
  const _NotificationSettingsView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Notifications',
      showBackButton: true,
      bottomNavigationBar: const _SaveBar(),
      body: BlocConsumer<NotificationSettingsCubit, NotificationSettingsState>(
        listenWhen: (prev, curr) =>
            prev.status != curr.status ||
            prev.errorMessage != curr.errorMessage,
        buildWhen: (prev, curr) =>
            prev.status != curr.status ||
            prev.current != curr.current ||
            prev.isLoaded != curr.isLoaded ||
            prev.currencySymbol != curr.currencySymbol,
        listener: (context, state) {
          if (state.status == NotificationSettingsStatus.saved) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(const SnackBar(content: Text('Settings saved')));
          }
          if (state.errorMessage != null) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
          }
        },
        builder: (context, state) {
          final cubit = context.read<NotificationSettingsCubit>();

          if (state.status == NotificationSettingsStatus.failure) {
            return Center(
              child: Padding(
                padding: EdgeInsets.all(AppSpacing.xl.w),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    ErrorBanner(
                      message: state.errorMessage ?? 'Something went wrong',
                    ),
                    SizedBox(height: AppSpacing.lg.h),
                    AppButton(
                      label: 'Try Again',
                      onPressed: cubit.loadSettings,
                    ),
                  ],
                ),
              ),
            );
          }

          if (!state.isLoaded) {
            return const Center(child: CircularProgressIndicator());
          }

          final prefs = state.current!;
          final prefix = '${state.currencySymbol} ';

          return SingleChildScrollView(
            child: SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    AppSpacing.verticalXl,
                    _NotificationToggles(
                      prefs: prefs,
                      cubit: cubit,
                      currencyPrefix: prefix,
                    ),
                    AppSpacing.verticalXl,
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

class _SaveBar extends StatelessWidget {
  const _SaveBar();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return BlocBuilder<NotificationSettingsCubit, NotificationSettingsState>(
      buildWhen: (prev, curr) =>
          prev.status != curr.status || prev.hasChanges != curr.hasChanges,
      builder: (context, state) {
        final cubit = context.read<NotificationSettingsCubit>();
        final isSaving = state.status == NotificationSettingsStatus.saving;

        return Container(
          padding: EdgeInsets.symmetric(
            horizontal: AppSpacing.xl.w,
            vertical: AppSpacing.lg.h,
          ),
          decoration: BoxDecoration(
            color: colors.surface.withValues(alpha: 0.9),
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
                label: 'Save Changes',
                isLoading: isSaving,
                onPressed: state.hasChanges && !isSaving ? cubit.save : null,
              ),
            ),
          ),
        );
      },
    );
  }
}

class _NotificationToggles extends StatelessWidget {
  const _NotificationToggles({
    required this.prefs,
    required this.cubit,
    required this.currencyPrefix,
  });

  final NotificationPreferences prefs;
  final NotificationSettingsCubit cubit;
  final String currencyPrefix;

  @override
  Widget build(BuildContext context) {
    final hasPlus = context.watch<EntitlementCubit>().state.hasPlus;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'NOTIFICATION TOGGLES',
          style: context.textTheme.labelSmall?.copyWith(
            color: context.colorScheme.onSurfaceVariant,
            letterSpacing: 1.2,
          ),
        ),
        SizedBox(height: AppSpacing.sm.h),
        NotificationToggleTile(
          title: 'Weekly spending summary',
          subtitle: 'Receive a curated report every Monday morning.',
          value: prefs.weeklyBrief,
          onChanged: (_) => cubit.toggleWeeklyBrief(),
        ),
        SizedBox(height: AppSpacing.sm.h),
        FeatureGate(
          flag: Flag.plusFeatureBudgetAlerts,
          child: NotificationToggleTile(
            title: 'Spending limits',
            subtitle:
                'Track your budget progress and get notified for high-value transactions.',
            value: prefs.spendingAlerts,
            onChanged: (_) => cubit.toggleSpendingAlerts(),
            isLocked: !hasPlus,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SizedBox(height: AppSpacing.md.h),
                ThresholdInput(
                  label: 'Large transaction alert',
                  value: prefs.largeTransactionThreshold,
                  onChanged: cubit.updateThreshold,
                  prefix: currencyPrefix,
                ),
                SizedBox(height: AppSpacing.sm.h),
                ThresholdInput(
                  label: 'Monthly spending alert',
                  value: prefs.monthlySpendingLimit,
                  onChanged: cubit.updateMonthlySpendingLimit,
                  prefix: currencyPrefix,
                ),
              ],
            ),
          ),
        ),
        SizedBox(height: AppSpacing.sm.h),
        NotificationToggleTile(
          title: 'Notify when transactions need review',
          subtitle: 'Alerts for uncategorized or suspicious activity.',
          value: prefs.reviewNeeded,
          onChanged: (_) => cubit.toggleReviewNeeded(),
        ),
      ],
    );
  }
}
