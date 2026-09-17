import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/analytics/activation_tracker.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/native/native_config.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/dashboard/cubit/dashboard_state.dart';
import 'package:raydar_mobile/features/dashboard/data/dashboard_repository.dart';

class DashboardCubit extends Cubit<DashboardState> {
  DashboardCubit({
    required DashboardRepository repository,
    required AppEventBus appEventBus,
    required ActivationTracker activationTracker,
    required NativeConfig nativeConfig,
  }) : _repo = repository,
       _activationTracker = activationTracker,
       _nativeConfig = nativeConfig,
       super(const DashboardState()) {
    _appEventSub = appEventBus.on<AppEvent>().listen((event) {
      if (event is TransactionUpdatedEvent ||
          event is DataRefreshRequestedEvent) {
        refresh();
      }
    });
  }

  final DashboardRepository _repo;
  final ActivationTracker _activationTracker;
  final NativeConfig _nativeConfig;
  StreamSubscription<AppEvent>? _appEventSub;

  @override
  Future<void> close() {
    _appEventSub?.cancel();
    return super.close();
  }

  Future<void> loadDashboard() async {
    emit(state.copyWith(status: DashboardStatus.loading));
    try {
      final overview = await _repo.fetchOverview();
      if (isClosed) return;
      _applyOverview(overview);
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
      _applyOverview(overview);
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to refresh dashboard', e, null);
      emit(state.copyWith(errorMessage: e.message));
    }
  }

  void _applyOverview(DashboardOverview overview) {
    unawaited(
      _nativeConfig.publishFromOverview(overview).catchError((Object _) {}),
    );
    emit(state.copyWith(status: DashboardStatus.loaded, overview: overview));
    if (overview.recentTransactions.isNotEmpty) {
      unawaited(_activationTracker.trackFirstTransactionSeen());
    }
  }
}
