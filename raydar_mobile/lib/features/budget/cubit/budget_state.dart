import 'package:raydar_mobile/core/models/models.dart';

enum BudgetViewStatus { initial, loading, loaded, failure }

class BudgetState {
  const BudgetState({
    this.status = BudgetViewStatus.initial,
    this.overview,
    this.errorMessage,
  });

  final BudgetViewStatus status;
  final BudgetOverview? overview;
  final String? errorMessage;

  BudgetState copyWith({
    BudgetViewStatus? status,
    BudgetOverview? overview,
    String? errorMessage,
  }) {
    return BudgetState(
      status: status ?? this.status,
      overview: overview ?? this.overview,
      errorMessage: errorMessage,
    );
  }
}
