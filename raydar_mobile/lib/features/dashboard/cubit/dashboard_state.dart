import 'package:raydar_mobile/core/models/models.dart';

enum DashboardStatus { initial, loading, loaded, failure }

class DashboardState {
  const DashboardState({
    this.status = DashboardStatus.initial,
    this.overview,
    this.errorMessage,
  });

  final DashboardStatus status;
  final DashboardOverview? overview;
  final String? errorMessage;

  bool get isEmpty =>
      overview != null &&
      overview!.recentTransactions.isEmpty &&
      overview!.categoryBreakdown.isEmpty;

  DashboardState copyWith({
    DashboardStatus? status,
    DashboardOverview? overview,
    String? errorMessage,
  }) {
    return DashboardState(
      status: status ?? this.status,
      overview: overview ?? this.overview,
      errorMessage: errorMessage,
    );
  }
}
