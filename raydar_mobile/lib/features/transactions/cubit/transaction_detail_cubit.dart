import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_detail_state.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';

class TransactionDetailCubit extends Cubit<TransactionDetailState> {
  TransactionDetailCubit({required TransactionRepository repository})
    : _repository = repository,
      super(const TransactionDetailState());

  final TransactionRepository _repository;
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
      ),
    );
  }

  void updateMerchant(String value) {
    emit(state.copyWith(editedMerchant: value));
  }

  void updateAmount(String value) {
    final parsed = double.tryParse(value);
    emit(state.copyWith(editedAmount: parsed));
  }

  void updateCategory(String value) {
    emit(state.copyWith(editedCategory: value));
  }

  Future<void> saveChanges() async {
    final transaction = state.transaction;
    if (transaction == null || !state.hasEdits) return;

    emit(state.copyWith(status: TransactionDetailStatus.saving));

    try {
      final updated = await _repository.updateTransaction(
        transaction.id,
        correctedCategory: state.editedCategory,
        correctedAmount: state.editedAmount,
        correctedMerchant: state.editedMerchant,
      );
      if (isClosed) return;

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
