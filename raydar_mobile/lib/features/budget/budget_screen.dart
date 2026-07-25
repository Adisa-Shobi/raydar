import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:intl/intl.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/currency_formatter.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/budget/budget_pace.dart';
import 'package:raydar_mobile/features/budget/cubit/budget_cubit.dart';
import 'package:raydar_mobile/features/budget/cubit/budget_state.dart';
import 'package:raydar_mobile/features/budget/data/budget_repository.dart';
import 'package:raydar_mobile/features/budget/widgets/pace_ring.dart';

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
      title: 'Spending',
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
    final displayState = resolveBudgetDisplayState(overview, DateTime.now());
    final color = paceColor(context, displayState);
    final copy = displayState.copy;
    final fillFraction = (overview.paceRatio / 1.5).clamp(0.0, 1.0);
    final symbol = currencySymbolFor(overview.currency);

    return PullToRefresh(
      onRefresh: context.read<BudgetCubit>().refresh,
      child: SingleChildScrollView(
        physics: const AlwaysScrollableScrollPhysics(),
        child: Padding(
          padding: EdgeInsets.symmetric(
            horizontal: AppSpacing.xl.w,
            vertical: AppSpacing.xxxl.h,
          ),
          child: Column(
            children: [
              Pill(
                label: copy.pillLabel,
                backgroundColor: displayState == BudgetDisplayState.building
                    ? context.colorScheme.surfaceContainerHigh
                    : color.withValues(alpha: 0.1),
                labelStyle: context.textTheme.labelSmall?.copyWith(
                  color: color,
                ),
              ),
              SizedBox(height: AppSpacing.xxxl.h),
              PaceRing(
                fillFraction: fillFraction,
                color: color,
                showFill: displayState != BudgetDisplayState.building,
                showMarker: displayState != BudgetDisplayState.building,
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      formatCurrency(overview.actualMtd, symbol: symbol),
                      style: context.textTheme.displaySmall?.copyWith(
                        fontWeight: FontWeight.w700,
                        color: context.colorScheme.primary,
                      ),
                    ),
                    SizedBox(height: AppSpacing.xs.h),
                    Text(
                      paceCaption(displayState, overview, symbol),
                      textAlign: TextAlign.center,
                      style: context.textTheme.bodySmall?.copyWith(
                        color: color,
                        fontWeight: FontWeight.w500,
                      ),
                    ),
                  ],
                ),
              ),
              SizedBox(height: AppSpacing.xxxl.h),
              Text(
                copy.sentence,
                textAlign: TextAlign.center,
                style: context.textTheme.headlineSmall?.copyWith(
                  color: context.colorScheme.primary,
                ),
              ),
              SizedBox(height: AppSpacing.md.h),
              Text(
                daysLeftLabel(overview.daysLeft),
                style: context.textTheme.bodySmall?.copyWith(
                  color: context.colorScheme.onSurfaceVariant,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

Color paceColor(BuildContext context, BudgetDisplayState state) {
  switch (state) {
    case BudgetDisplayState.building:
      return context.colorScheme.onSurfaceVariant;
    case BudgetDisplayState.ahead:
      return AppColors.caution;
    case BudgetDisplayState.fresh:
    case BudgetDisplayState.onTrack:
      return AppColors.accentBlue;
  }
}

String paceCaption(
  BudgetDisplayState state,
  BudgetOverview overview,
  String symbol,
) {
  switch (state) {
    case BudgetDisplayState.building:
      return 'Still learning your habits';
    case BudgetDisplayState.fresh:
      return 'Right on track so far';
    case BudgetDisplayState.onTrack:
    case BudgetDisplayState.ahead:
      final diff = overview.expectedMtd - overview.actualMtd;
      if (diff.sign == 0) return 'Right on pace';
      final amount = formatCurrency(diff.abs(), symbol: symbol);
      return diff.sign > 0 ? '$amount under usual' : '$amount over usual';
  }
}

String daysLeftLabel(int daysLeft) {
  final month = DateFormat.MMMM().format(DateTime.now());
  final unit = daysLeft == 1 ? 'day' : 'days';
  return '$daysLeft $unit left in $month';
}
