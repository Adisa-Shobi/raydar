import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_preferences_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_preferences_state.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/onboarding/widgets/step_indicator.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';
import 'package:raydar_mobile/features/settings/widgets/notification_toggle_tile.dart';
import 'package:raydar_mobile/features/settings/widgets/threshold_input.dart';

class OnboardingPreferencesScreen extends StatelessWidget {
  const OnboardingPreferencesScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => OnboardingPreferencesCubit(
        settingsRepository: context.read<SettingsRepository>(),
        onboardingRepository: context.read<OnboardingRepository>(),
        authCubit: context.read<AuthCubit>(),
      ),
      child: const _OnboardingPreferencesView(),
    );
  }
}

class _OnboardingPreferencesView extends StatelessWidget {
  const _OnboardingPreferencesView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      bottomNavigationBar: const _BottomBar(),
      body: BlocConsumer<OnboardingPreferencesCubit, OnboardingPreferencesState>(
        listenWhen: (prev, curr) =>
            prev.status != curr.status ||
            prev.errorMessage != curr.errorMessage,
        listener: (context, state) {
          if (state.status == OnboardingPreferencesStatus.done) {
            context.go(Routes.home);
          }
          if (state.errorMessage != null) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
          }
        },
        builder: (context, state) {
          final cubit = context.read<OnboardingPreferencesCubit>();
          final isLoading = state.status == OnboardingPreferencesStatus.loading;

          Widget buildHeader() {
            return Row(
              children: [
                GestureDetector(
                  onTap: () => context.go(Routes.onboardingSenders),
                  child: Icon(
                    Icons.arrow_back,
                    color: context.colorScheme.onSurface,
                  ),
                ),
                const Spacer(),
                const StepIndicator(current: 3, total: 4),
                const Spacer(),
                SizedBox(width: AppSpacing.xl.w),
              ],
            );
          }

          Widget buildTitle() {
            return Column(
              children: [
                Text(
                  'Set your preferences',
                  style: context.textTheme.headlineMedium?.copyWith(
                    fontWeight: FontWeight.w700,
                    color: context.colorScheme.primary,
                  ),
                  textAlign: TextAlign.center,
                ),
                SizedBox(height: AppSpacing.sm.h),
                Text(
                  'Customize how Raydar handles your financial data and alerts.',
                  style: context.textTheme.bodyMedium?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                  ),
                  textAlign: TextAlign.center,
                ),
              ],
            );
          }

          Widget buildCurrencySection() {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'PRIMARY CURRENCY',
                  style: context.textTheme.labelSmall?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                    letterSpacing: 1.2,
                  ),
                ),
                SizedBox(height: AppSpacing.sm.h),
                CurrencySelector(
                  currencies: state.currencies,
                  selectedCode: state.baseCurrency,
                  onSelected: cubit.updateCurrency,
                ),
              ],
            );
          }

          Widget buildNotificationSection() {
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
                  value: state.weeklyBrief,
                  onChanged: (_) => cubit.toggleWeeklyBrief(),
                ),
                SizedBox(height: AppSpacing.sm.h),
                NotificationToggleTile(
                  title: 'Spending limits',
                  subtitle:
                      'Track your budget progress and get notified for high-value transactions.',
                  value: state.spendingAlerts,
                  onChanged: (_) => cubit.toggleSpendingAlerts(),
                  child: Column(
                    children: [
                      ThresholdInput(
                        label: 'Alert for transactions over',
                        value: state.largeTransactionThreshold,
                        onChanged: cubit.updateThreshold,
                        prefix: '${state.currencySymbol} ',
                      ),
                      SizedBox(height: AppSpacing.md.h),
                      ThresholdInput(
                        label: 'Set monthly limit',
                        value: state.monthlySpendingLimit,
                        onChanged: cubit.updateMonthlySpendingLimit,
                        prefix: '${state.currencySymbol} ',
                      ),
                    ],
                  ),
                ),
                SizedBox(height: AppSpacing.sm.h),
                NotificationToggleTile(
                  title: 'Notify when transactions need review',
                  subtitle: 'Alerts for uncategorized or suspicious activity.',
                  value: state.reviewNeeded,
                  onChanged: (_) => cubit.toggleReviewNeeded(),
                ),
              ],
            );
          }

          if (isLoading) {
            return const Center(child: CircularProgressIndicator());
          }

          return SingleChildScrollView(
            child: SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    SizedBox(height: AppSpacing.lg.h),
                    buildHeader(),
                    AppSpacing.verticalXl,
                    buildTitle(),
                    AppSpacing.verticalXxl,
                    buildCurrencySection(),
                    AppSpacing.verticalXxl,
                    buildNotificationSection(),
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

class _BottomBar extends StatelessWidget {
  const _BottomBar();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return BlocBuilder<OnboardingPreferencesCubit, OnboardingPreferencesState>(
      buildWhen: (prev, curr) => prev.status != curr.status,
      builder: (context, state) {
        final cubit = context.read<OnboardingPreferencesCubit>();
        final isSubmitting =
            state.status == OnboardingPreferencesStatus.submitting;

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
                  onPressed: isSubmitting
                      ? null
                      : () => context.go(Routes.onboardingSenders),
                  child: Text(
                    'BACK',
                    style: context.textTheme.bodyMedium?.copyWith(
                      color: colors.onSurfaceVariant,
                    ),
                  ),
                ),
                const Spacer(),
                AppButton(
                  label: 'FINISH SETUP',
                  icon: Icons.check,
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
