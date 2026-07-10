import 'package:decimal/decimal.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_detail_state.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';

class TransactionDetailCubit extends Cubit<TransactionDetailState> {
  TransactionDetailCubit({
    required TransactionRepository repository,
    required AppEventBus appEventBus,
  }) : _repository = repository,
       _appEventBus = appEventBus,
       super(const TransactionDetailState());

  final TransactionRepository _repository;
  final AppEventBus _appEventBus;
  late final String _transactionId;

  /// Fetches the full transaction and categories in parallel.
  Future<void> loadTransaction(String id) async {
    _transactionId = id;
    emit(state.copyWith(status: TransactionDetailStatus.loading));

    try {
      final results = await Future.wait([
        _repository.fetchTransaction(id),
        _repository.fetchCategories(),
      ]);
      if (isClosed) return;

      emit(
        state.copyWith(
          status: TransactionDetailStatus.loaded,
          transaction: results[0] as Transaction,
          categories: results[1] as List<TransactionCategory>,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to load transaction', e);
      emit(
        state.copyWith(
          status: TransactionDetailStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  /// Retries loading the transaction using the stored ID.
  Future<void> retry() => loadTransaction(_transactionId);

  void startEditing() {
    emit(state.copyWith(isEditing: true));
  }

  void cancelEditing() {
    emit(
      state.copyWith(
        isEditing: false,
        editedMerchant: null,
        editedAmount: null,
        editedCategory: null,
        errorMessage: null,
      ),
    );
  }

  void updateMerchant(String value) {
    emit(state.copyWith(editedMerchant: value, errorMessage: null));
  }

  void updateAmount(String value) {
    emit(state.copyWith(editedAmount: value, errorMessage: null));
  }

  void updateCategory(String value) {
    emit(state.copyWith(editedCategory: value, errorMessage: null));
  }

  Future<void> saveChanges() async {
    final transaction = state.transaction;
    if (transaction == null || !state.hasEdits) return;

    // Validation
    if (state.editedMerchant != null && state.editedMerchant!.trim().isEmpty) {
      emit(state.copyWith(errorMessage: null));
      emit(state.copyWith(errorMessage: 'Merchant name cannot be empty.'));
      return;
    }

    Decimal? parsedAmount;
    if (state.editedAmount != null) {
      parsedAmount = Decimal.tryParse(state.editedAmount!);
      if (parsedAmount == null) {
        emit(state.copyWith(errorMessage: null));
        emit(state.copyWith(errorMessage: 'Invalid amount format.'));
        return;
      }
      if (parsedAmount.sign <= 0) {
        emit(state.copyWith(errorMessage: null));
        emit(state.copyWith(errorMessage: 'Amount must be greater than zero.'));
        return;
      }
    }

    if (state.editedCategory != null && state.editedCategory!.trim().isEmpty) {
      emit(state.copyWith(errorMessage: null));
      emit(state.copyWith(errorMessage: 'Category cannot be empty.'));
      return;
    }

    emit(
      state.copyWith(
        status: TransactionDetailStatus.saving,
        errorMessage: null,
      ),
    );

    try {
      final updated = await _repository.updateTransaction(
        transaction.id,
        correctedCategory: state.editedCategory,
        correctedAmount: parsedAmount,
        correctedMerchant: state.editedMerchant,
      );
      if (isClosed) return;

      _appEventBus.emit(TransactionUpdatedEvent(updated));

      emit(
        state.copyWith(
          status: TransactionDetailStatus.saved,
          transaction: updated,
          isEditing: false,
          editedMerchant: null,
          editedAmount: null,
          editedCategory: null,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to save transaction', e);
      emit(
        state.copyWith(
          status: TransactionDetailStatus.loaded,
          errorMessage: e.message,
        ),
      );
    }
  }
}
