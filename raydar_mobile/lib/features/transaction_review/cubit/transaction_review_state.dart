import 'package:decimal/decimal.dart';
import 'package:raydar_mobile/core/models/models.dart';

enum TransactionReviewStatus { initial, loading, loaded, failure }

/// Sentinel for nullable copyWith fields.
const _sentinel = Object();

class TransactionReviewState {
  const TransactionReviewState({
    this.status = TransactionReviewStatus.initial,
    this.transactions = const [],
    this.sessionTotal = 0,
    this.cursor,
    this.hasMore = false,
    this.isLoadingMore = false,
    this.reviewedCount = 0,
    this.isEditing = false,
    this.editedCategory,
    this.editedAmount,
    this.errorMessage,
    this.categories = const [],
    this.undoTransaction,
    this.undoAction,
  });

  final TransactionReviewStatus status;
  final List<Transaction> transactions;
  final int sessionTotal;
  final String? cursor;
  final bool hasMore;
  final bool isLoadingMore;
  final int reviewedCount;
  final bool isEditing;
  final String? editedCategory;
  final Decimal? editedAmount;
  final String? errorMessage;
  final List<TransactionCategory> categories;
  final Transaction? undoTransaction;
  final String? undoAction;

  Transaction? get currentTransaction =>
      transactions.isNotEmpty ? transactions.first : null;

  String get progress {
    if (sessionTotal == 0) return '0 of 0';
    final current = (reviewedCount + 1).clamp(1, sessionTotal);
    return '$current of $sessionTotal';
  }

  bool get isEmpty =>
      status == TransactionReviewStatus.loaded &&
      transactions.isEmpty &&
      !hasMore &&
      !isLoadingMore;

  bool get hasEdits => editedCategory != null || editedAmount != null;

  TransactionReviewState copyWith({
    TransactionReviewStatus? status,
    List<Transaction>? transactions,
    int? sessionTotal,
    Object? cursor = _sentinel,
    bool? hasMore,
    bool? isLoadingMore,
    int? reviewedCount,
    bool? isEditing,
    Object? editedCategory = _sentinel,
    Object? editedAmount = _sentinel,
    Object? errorMessage = _sentinel,
    List<TransactionCategory>? categories,
    Object? undoTransaction = _sentinel,
    Object? undoAction = _sentinel,
  }) {
    return TransactionReviewState(
      status: status ?? this.status,
      transactions: transactions ?? this.transactions,
      sessionTotal: sessionTotal ?? this.sessionTotal,
      cursor: cursor == _sentinel ? this.cursor : cursor as String?,
      hasMore: hasMore ?? this.hasMore,
      isLoadingMore: isLoadingMore ?? this.isLoadingMore,
      reviewedCount: reviewedCount ?? this.reviewedCount,
      isEditing: isEditing ?? this.isEditing,
      editedCategory: editedCategory == _sentinel
          ? this.editedCategory
          : editedCategory as String?,
      editedAmount: editedAmount == _sentinel
          ? this.editedAmount
          : editedAmount as Decimal?,
      errorMessage: errorMessage == _sentinel
          ? this.errorMessage
          : errorMessage as String?,
      categories: categories ?? this.categories,
      undoTransaction: undoTransaction == _sentinel
          ? this.undoTransaction
          : undoTransaction as Transaction?,
      undoAction: undoAction == _sentinel
          ? this.undoAction
          : undoAction as String?,
    );
  }
}
