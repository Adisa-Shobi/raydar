import 'package:raydar_mobile/core/models/models.dart';

enum TransactionDetailStatus {
  initial,
  loading,
  loaded,
  saving,
  saved,
  failure,
}

/// Sentinel for nullable copyWith fields.
const _sentinel = Object();

class TransactionDetailState {
  const TransactionDetailState({
    this.status = TransactionDetailStatus.initial,
    this.transaction,
    this.isEditing = false,
    this.editedMerchant,
    this.editedAmount,
    this.editedCategory,
    this.categories = const [],
    this.errorMessage,
  });

  final TransactionDetailStatus status;
  final Transaction? transaction;
  final bool isEditing;
  final String? editedMerchant;
  final String? editedAmount;
  final String? editedCategory;
  final List<TransactionCategory> categories;
  final String? errorMessage;

  bool get hasEdits =>
      editedMerchant != null || editedAmount != null || editedCategory != null;

  TransactionDetailState copyWith({
    TransactionDetailStatus? status,
    Object? transaction = _sentinel,
    bool? isEditing,
    Object? editedMerchant = _sentinel,
    Object? editedAmount = _sentinel,
    Object? editedCategory = _sentinel,
    List<TransactionCategory>? categories,
    Object? errorMessage = _sentinel,
  }) {
    return TransactionDetailState(
      status: status ?? this.status,
      transaction: transaction == _sentinel
          ? this.transaction
          : transaction as Transaction?,
      isEditing: isEditing ?? this.isEditing,
      editedMerchant: editedMerchant == _sentinel
          ? this.editedMerchant
          : editedMerchant as String?,
      editedAmount: editedAmount == _sentinel
          ? this.editedAmount
          : editedAmount as String?,
      editedCategory: editedCategory == _sentinel
          ? this.editedCategory
          : editedCategory as String?,
      categories: categories ?? this.categories,
      errorMessage: errorMessage == _sentinel
          ? this.errorMessage
          : errorMessage as String?,
    );
  }
}
