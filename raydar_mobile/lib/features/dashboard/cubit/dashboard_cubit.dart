import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/dashboard/cubit/dashboard_state.dart';
import 'package:raydar_mobile/features/dashboard/data/dashboard_repository.dart';

class DashboardCubit extends Cubit<DashboardState> {
  DashboardCubit({required DashboardRepository repository})
    : _repo = repository,
      super(const DashboardState());

  final DashboardRepository _repo;

  Future<void> loadDashboard() async {
    emit(state.copyWith(status: DashboardStatus.loading));
    try {
      final overview = await _repo.fetchOverview();
      if (isClosed) return;
      emit(state.copyWith(status: DashboardStatus.loaded, overview: overview));
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to load dashboard', e, null);
      emit(
        state.copyWith(
          status: DashboardStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  Future<void> refresh() async {
    try {
      final overview = await _repo.fetchOverview();
      if (isClosed) return;
      emit(state.copyWith(status: DashboardStatus.loaded, overview: overview));
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to refresh dashboard', e, null);
      emit(state.copyWith(errorMessage: e.message));
    }
  }
}
