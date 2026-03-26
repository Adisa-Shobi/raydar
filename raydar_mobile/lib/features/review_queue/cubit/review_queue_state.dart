import 'package:raydar_mobile/core/models/models.dart';

enum ReviewQueueStatus { initial, loading, loaded, failure }

/// Sentinel for nullable copyWith fields.
const _sentinel = Object();

class ReviewQueueState {
  const ReviewQueueState({
    this.status = ReviewQueueStatus.initial,
    this.transactions = const [],
    this.initialCount = 0,
    this.isEditing = false,
    this.editedMerchant,
    this.editedCategory,
    this.editedAmount,
    this.isSubmitting = false,
    this.errorMessage,
    this.categories = const [],
    this.undoTransaction,
    this.undoIndex,
    this.undoAction,
  });

  final ReviewQueueStatus status;
  final List<Transaction> transactions;
  final int initialCount;
  final bool isEditing;
  final String? editedMerchant;
  final String? editedCategory;
  final double? editedAmount;
  final bool isSubmitting;
  final String? errorMessage;
  final List<TransactionCategory> categories;
  final Transaction? undoTransaction;
  final int? undoIndex;
  final String? undoAction;

  Transaction? get currentTransaction =>
      transactions.isNotEmpty ? transactions.first : null;

  String get progress {
    final reviewed = initialCount - transactions.length;
    return '${reviewed + 1} of $initialCount';
  }

  bool get isEmpty =>
      status == ReviewQueueStatus.loaded && transactions.isEmpty;

  bool get hasEdits =>
      editedMerchant != null || editedCategory != null || editedAmount != null;

  ReviewQueueState copyWith({
    ReviewQueueStatus? status,
    List<Transaction>? transactions,
    int? initialCount,
    bool? isEditing,
    Object? editedMerchant = _sentinel,
    Object? editedCategory = _sentinel,
    Object? editedAmount = _sentinel,
    bool? isSubmitting,
    Object? errorMessage = _sentinel,
    List<TransactionCategory>? categories,
    Object? undoTransaction = _sentinel,
    Object? undoIndex = _sentinel,
    Object? undoAction = _sentinel,
  }) {
    return ReviewQueueState(
      status: status ?? this.status,
      transactions: transactions ?? this.transactions,
      initialCount: initialCount ?? this.initialCount,
      isEditing: isEditing ?? this.isEditing,
      editedMerchant: editedMerchant == _sentinel
          ? this.editedMerchant
          : editedMerchant as String?,
      editedCategory: editedCategory == _sentinel
          ? this.editedCategory
          : editedCategory as String?,
      editedAmount: editedAmount == _sentinel
          ? this.editedAmount
          : editedAmount as double?,
      isSubmitting: isSubmitting ?? this.isSubmitting,
      errorMessage: errorMessage == _sentinel
          ? this.errorMessage
          : errorMessage as String?,
      categories: categories ?? this.categories,
      undoTransaction: undoTransaction == _sentinel
          ? this.undoTransaction
          : undoTransaction as Transaction?,
      undoIndex: undoIndex == _sentinel ? this.undoIndex : undoIndex as int?,
      undoAction: undoAction == _sentinel
          ? this.undoAction
          : undoAction as String?,
    );
  }
}
