import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/utils/currency_formatter.dart';

/// How the pace hero should render, resolved from [BudgetOverview] + the
/// current date. Distinct from [BudgetStatus] (the API's pace signal) —
/// this also folds in the fresh-start-of-month framing.
enum BudgetDisplayState { building, fresh, onTrack, ahead }

/// Resolves how the pace hero should read. Fresh-start and building-baseline
/// framing both take priority over the raw ahead/on-track pace signal — a
/// new user or the first few days of the month never see a judgment.
BudgetDisplayState resolveBudgetDisplayState(
  BudgetOverview overview,
  DateTime now,
) {
  if (!overview.baselineAvailable ||
      overview.status == BudgetStatus.buildingBaseline ||
      overview.status == BudgetStatus.unknown) {
    return BudgetDisplayState.building;
  }
  if (now.day <= 3) return BudgetDisplayState.fresh;
  return overview.status == BudgetStatus.ahead
      ? BudgetDisplayState.ahead
      : BudgetDisplayState.onTrack;
}

/// State color for the headline, the actual-spend line, and the today dot.
/// No red, no pass/fail — pace is never a judgment, so "ahead" gets caution
/// amber, not error red.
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

/// Fresh-start banner copy — only shown in [BudgetDisplayState.fresh].
String paceFreshBanner(DateTime now) =>
    "You're starting ${DateFormat.MMMM().format(now)} fresh.";

/// Amount-led headline sentence. onTrack/ahead read off the actual-vs-expected
/// sign directly rather than trusting the state name — onTrack still covers
/// ratios up to the ahead threshold, so it can land on either side of typical.
String paceHeadline(BudgetDisplayState state, BudgetOverview overview) {
  switch (state) {
    case BudgetDisplayState.building:
      return 'Getting to know your spending';
    case BudgetDisplayState.fresh:
      return '${overview.actualMtd.display} so far this month';
    case BudgetDisplayState.onTrack:
    case BudgetDisplayState.ahead:
      final diff = overview.actualMtd.amount - overview.expectedMtd.amount;
      if (diff.sign == 0) return 'Right on pace with a typical month';
      final amount = formatCurrency(
        diff.abs(),
        currencyCode: overview.currency,
      );
      return diff.sign > 0
          ? '$amount over a typical month'
          : 'About $amount under a typical month';
  }
}

/// Sub-line: the concrete backing for the headline.
String paceSubline(
  BudgetDisplayState state,
  BudgetOverview overview,
  DateTime now,
) {
  if (state == BudgetDisplayState.building) {
    return "We'll show how you compare to a typical month once we have a "
        'few weeks of history.';
  }
  return "You've spent ${overview.actualMtd.display} of a typical "
      '${overview.expectedMtd.display} by day ${now.day}.';
}
