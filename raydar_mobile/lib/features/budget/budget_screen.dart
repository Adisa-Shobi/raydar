import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/budget/budget_pace.dart';
import 'package:raydar_mobile/features/budget/cubit/budget_cubit.dart';
import 'package:raydar_mobile/features/budget/cubit/budget_state.dart';
import 'package:raydar_mobile/features/budget/data/budget_repository.dart';
import 'package:raydar_mobile/features/budget/widgets/budget_totals_row.dart';
import 'package:raydar_mobile/features/budget/widgets/pace_trend.dart';

class BudgetScreen extends StatelessWidget {
  const BudgetScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => BudgetCubit(
        repository: context.read<BudgetRepository>(),
        appEventBus: sl<AppEventBus>(),
      )..loadBudget(),
      child: const _BudgetView(),
    );
  }
}

class _BudgetView extends StatelessWidget {
  const _BudgetView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      body: BlocBuilder<BudgetCubit, BudgetState>(
        builder: (context, state) {
          if (state.status == BudgetViewStatus.failure &&
              state.overview == null) {
            return buildErrorState(context, state);
          }

          if (state.overview == null) {
            return const Center(child: CircularProgressIndicator());
          }

          return buildPaceHero(context, state.overview!);
        },
      ),
    );
  }

  Widget buildErrorState(BuildContext context, BudgetState state) {
    return StatusMessage(
      icon: Icons.cloud_off_outlined,
      title: 'Something went wrong',
      subtitle: state.errorMessage ?? 'Could not load your spending pace.',
      actionLabel: 'Try again',
      onAction: context.read<BudgetCubit>().loadBudget,
      actionVariant: AppButtonVariant.outlined,
    );
  }

  Widget buildPaceHero(BuildContext context, BudgetOverview overview) {
    final now = DateTime.now();
    final displayState = resolveBudgetDisplayState(overview, now);
    final color = paceColor(context, displayState);

    Widget buildFreshBanner() {
      return Pill(
        label: '◆ ${paceFreshBanner(now)}',
        backgroundColor: color.withValues(alpha: 0.1),
        labelStyle: context.textTheme.labelSmall?.copyWith(color: color),
      );
    }

    Widget buildHeadline() {
      return Text(
        paceHeadline(displayState, overview),
        style: context.textTheme.headlineSmall?.copyWith(color: color),
      );
    }

    Widget buildSubline() {
      return Text(
        paceSubline(displayState, overview, now),
        style: context.textTheme.bodySmall?.copyWith(
          color: context.colorScheme.onSurfaceVariant,
        ),
      );
    }

    return PullToRefresh(
      onRefresh: context.read<BudgetCubit>().refresh,
      child: SingleChildScrollView(
        physics: const AlwaysScrollableScrollPhysics(),
        child: Padding(
          padding: EdgeInsets.symmetric(
            horizontal: AppSpacing.xl.w,
            vertical: AppSpacing.xxl.h,
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (displayState == BudgetDisplayState.fresh) ...[
                buildFreshBanner(),
                AppSpacing.verticalLg,
              ],
              const SectionLabel('This month so far'),
              AppSpacing.verticalSm,
              buildHeadline(),
              AppSpacing.verticalXs,
              buildSubline(),
              AppSpacing.verticalXxl,
              PaceTrend(series: overview.series, now: now, color: color),
              AppSpacing.verticalXxl,
              BudgetTotalsRow(
                spentSoFar: overview.actualMtd.display,
                typicalByNow: displayState == BudgetDisplayState.building
                    ? null
                    : overview.expectedMtd.display,
                daysLeft: overview.daysLeft,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
