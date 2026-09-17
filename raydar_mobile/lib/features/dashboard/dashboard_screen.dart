import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/analytics/activation_tracker.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/native/native_config.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/dashboard/cubit/dashboard_cubit.dart';
import 'package:raydar_mobile/features/dashboard/cubit/dashboard_state.dart';
import 'package:raydar_mobile/features/dashboard/data/dashboard_repository.dart';
import 'package:raydar_mobile/features/dashboard/widgets/allocation_bar.dart';
import 'package:raydar_mobile/features/dashboard/widgets/dashboard_skeleton.dart';
import 'package:raydar_mobile/features/dashboard/widgets/empty_dashboard.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/features/dashboard/widgets/notification_reminder_banner.dart';
import 'package:raydar_mobile/features/dashboard/widgets/review_banner.dart';
import 'package:raydar_mobile/features/dashboard/widgets/spending_hero.dart';
import 'package:raydar_mobile/features/plus/widgets/frozen_ledger_banner.dart';
import 'package:raydar_mobile/features/plus/widgets/trial_banner.dart';

class DashboardScreen extends StatelessWidget {
  const DashboardScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => DashboardCubit(
        repository: context.read<DashboardRepository>(),
        appEventBus: sl<AppEventBus>(),
        activationTracker: sl<ActivationTracker>(),
        nativeConfig: sl<NativeConfig>(),
      )..loadDashboard(),
      child: const _DashboardView(),
    );
  }
}

class _DashboardView extends StatelessWidget {
  const _DashboardView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      body: BlocBuilder<DashboardCubit, DashboardState>(
        builder: (context, state) {
          if (state.status == DashboardStatus.failure) {
            return _buildErrorState(context, state);
          }

          if (state.status == DashboardStatus.loading ||
              state.status == DashboardStatus.initial) {
            return const DashboardSkeleton();
          }

          if (state.isEmpty) {
            return PullToRefresh(
              onRefresh: () => _refreshAll(context),
              child: SingleChildScrollView(
                physics: const AlwaysScrollableScrollPhysics(),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    const TrialBanner(),
                    const FrozenLedgerBanner(),
                    EmptyDashboard(
                      onAddSender: () =>
                          context.push(SettingsRoutes.manageSenders),
                      currencySymbol:
                          state.overview!.currentMonthSpending.currencySymbol,
                      decimalPlaces:
                          state.overview!.currentMonthSpending.decimalPlaces,
                    ),
                    SizedBox(height: BottomNavBar.navBarClearance.h),
                  ],
                ),
              ),
            );
          }

          return _buildLoadedState(context, state);
        },
      ),
    );
  }

  // Re-fetches entitlement too: the cached EntitlementCubit only updates on an
  // explicit fetch, so a converted/lapsed trial flips the banner here.
  Future<void> _refreshAll(BuildContext context) => Future.wait([
    context.read<DashboardCubit>().refresh(),
    context.read<EntitlementCubit>().refresh(),
  ]);

  Widget _buildErrorState(BuildContext context, DashboardState state) {
    return Center(
      child: Padding(
        padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Icon(
              Icons.cloud_off_outlined,
              size: 48.r,
              color: context.colorScheme.onSurfaceVariant.withValues(
                alpha: 0.4,
              ),
            ),
            SizedBox(height: AppSpacing.xl.h),
            Text(
              state.errorMessage ?? 'Something went wrong',
              textAlign: TextAlign.center,
              style: context.textTheme.bodyMedium?.copyWith(
                color: context.colorScheme.onSurfaceVariant,
              ),
            ),
            SizedBox(height: AppSpacing.xl.h),
            AppButton(
              onPressed: context.read<DashboardCubit>().loadDashboard,
              label: 'Try again',
              variant: AppButtonVariant.outlined,
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildLoadedState(BuildContext context, DashboardState state) {
    final overview = state.overview!;
    final groups = TransactionGroup.groupByDate(
      overview.recentTransactions,
      onTransactionTap: (txn) => context.push('/transactions/${txn.id}'),
    );

    return PullToRefresh(
      onRefresh: () => _refreshAll(context),
      child: SingleChildScrollView(
        physics: const AlwaysScrollableScrollPhysics(),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const TrialBanner(),
            const FrozenLedgerBanner(),
            SpendingHero(
              total: overview.currentMonthSpending.total,
              changePercent: overview.monthOverMonthChangePercent,
              currencySymbol: overview.currentMonthSpending.currencySymbol,
              decimalPlaces: overview.currentMonthSpending.decimalPlaces,
            ),
            if (overview.pendingReviewCount > 0) ...[
              ReviewBanner(reviewCount: overview.pendingReviewCount),
              SizedBox(height: AppSpacing.lg.h),
              NotificationReminderBanner(
                reviewCount: overview.pendingReviewCount,
              ),
            ],
            AllocationBar(categories: overview.categoryBreakdown),
            SizedBox(height: AppSpacing.xxl.h),
            // Recent Activity header
            Padding(
              padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
              child: Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Text(
                    'Recent Activity',
                    style: context.textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.w600,
                      color: context.colorScheme.primary,
                    ),
                  ),
                  GestureDetector(
                    onTap: () => context.push(Routes.transactions),
                    child: Text(
                      'View All',
                      style: context.textTheme.bodyMedium?.copyWith(
                        fontWeight: FontWeight.w600,
                        color: AppColors.accentBlue,
                      ),
                    ),
                  ),
                ],
              ),
            ),
            SizedBox(height: AppSpacing.lg.h),
            // Transaction groups
            Padding(
              padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
              child: Column(
                children: groups
                    .map(
                      (group) => Padding(
                        padding: EdgeInsets.only(bottom: AppSpacing.xl.h),
                        child: group,
                      ),
                    )
                    .toList(),
              ),
            ),
            // Bottom padding for nav bar
            SizedBox(height: BottomNavBar.navBarClearance.h),
          ],
        ),
      ),
    );
  }
}
