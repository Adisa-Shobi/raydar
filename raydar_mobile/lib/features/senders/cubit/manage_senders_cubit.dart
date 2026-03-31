import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/senders/cubit/manage_senders_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

class ManageSendersCubit extends Cubit<ManageSendersState> {
  ManageSendersCubit({required SenderRepository repository})
    : _repository = repository,
      super(const ManageSendersState());

  final SenderRepository _repository;

  Future<void> loadSenders() async {
    emit(state.copyWith(status: ManageSendersStatus.loading));

    try {
      final senders = await _repository.fetchSenders();
      if (isClosed) return;
      emit(
        state.copyWith(status: ManageSendersStatus.success, senders: senders),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: ManageSendersStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  Future<void> toggleActive(String id) async {
    final index = state.senders.indexWhere((s) => s.id == id);
    if (index == -1) return;

    final sender = state.senders[index];
    final newActive = !sender.isActive;

    // Optimistic update
    final updated = List.of(state.senders);
    updated[index] = sender.copyWith(isActive: newActive);
    emit(state.copyWith(senders: updated));

    try {
      await _repository.updateSender(id, isActive: newActive);
    } on ApiException catch (e) {
      if (isClosed) return;
      // Revert on failure — re-lookup by id since the list may have changed
      final revertIndex = state.senders.indexWhere((s) => s.id == id);
      if (revertIndex != -1) {
        final reverted = List.of(state.senders);
        reverted[revertIndex] = sender;
        emit(state.copyWith(senders: reverted, errorMessage: e.message));
      } else {
        emit(state.copyWith(errorMessage: e.message));
      }
    }
  }

  Future<void> deleteSender(String id) async {
    final previous = List.of(state.senders);

    // Optimistic removal
    emit(
      state.copyWith(senders: state.senders.where((s) => s.id != id).toList()),
    );

    try {
      await _repository.deleteSender(id);
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.warning('Could not delete sender: ${e.message}');
      emit(state.copyWith(senders: previous, errorMessage: e.message));
    }
  }
}
