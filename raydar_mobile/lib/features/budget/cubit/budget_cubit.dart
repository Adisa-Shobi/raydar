import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/budget/cubit/budget_state.dart';
import 'package:raydar_mobile/features/budget/data/budget_repository.dart';

class BudgetCubit extends Cubit<BudgetState> {
  BudgetCubit({
    required BudgetRepository repository,
    required AppEventBus appEventBus,
  }) : _repo = repository,
       super(const BudgetState()) {
    _appEventSub = appEventBus.on<AppEvent>().listen((event) {
      if (event is TransactionUpdatedEvent ||
          event is DataRefreshRequestedEvent) {
        refresh();
      }
    });
  }

  final BudgetRepository _repo;
  StreamSubscription<AppEvent>? _appEventSub;

  @override
  Future<void> close() {
    _appEventSub?.cancel();
    return super.close();
  }

  Future<void> loadBudget() async {
    emit(state.copyWith(status: BudgetViewStatus.loading));
    try {
      final overview = await _repo.fetchOverview();
      if (isClosed) return;
      emit(state.copyWith(status: BudgetViewStatus.loaded, overview: overview));
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to load budget', e, null);
      emit(
        state.copyWith(
          status: BudgetViewStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  Future<void> refresh() async {
    try {
      final overview = await _repo.fetchOverview();
      if (isClosed) return;
      emit(state.copyWith(status: BudgetViewStatus.loaded, overview: overview));
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to refresh budget', e, null);
      emit(state.copyWith(errorMessage: e.message));
    }
  }
}
