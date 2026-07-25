import 'package:raydar_mobile/core/models/models.dart';

/// How the pace hero should render, resolved from [BudgetOverview] + the
/// current date. Distinct from [BudgetStatus] (the API's pace signal) —
/// this also folds in the fresh-start-of-month framing.
enum BudgetDisplayState { building, fresh, onTrack, ahead }

class BudgetPaceCopy {
  const BudgetPaceCopy({required this.sentence, required this.pillLabel});

  final String sentence;
  final String pillLabel;
}

const Map<BudgetDisplayState, BudgetPaceCopy> _copyByState = {
  BudgetDisplayState.building: BudgetPaceCopy(
    sentence: 'Getting to know your spending. Check back in a few weeks.',
    pillLabel: 'Getting started',
  ),
  BudgetDisplayState.onTrack: BudgetPaceCopy(
    sentence: "You're spending about as usual this month.",
    pillLabel: 'On track',
  ),
  BudgetDisplayState.ahead: BudgetPaceCopy(
    sentence: "You're spending a bit faster than usual this month.",
    pillLabel: 'Spending faster',
  ),
  BudgetDisplayState.fresh: BudgetPaceCopy(
    sentence: "A couple of days in. You'll see how the month is going soon.",
    pillLabel: 'New month',
  ),
};

extension BudgetDisplayStateCopy on BudgetDisplayState {
  BudgetPaceCopy get copy => _copyByState[this]!;
}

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
