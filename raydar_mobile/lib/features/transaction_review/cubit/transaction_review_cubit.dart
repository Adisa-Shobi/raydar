import 'dart:async';

import 'package:decimal/decimal.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/transaction_review/cubit/transaction_review_state.dart';
import 'package:raydar_mobile/features/transaction_review/data/transaction_review_repository.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';

/// Holds the deferred API call data for a swipe action.
class _PendingReview {
  _PendingReview({
    required this.transactionId,
    required this.action,
    this.correctedCategory,
    this.correctedAmount,
  });

  final String transactionId;
  final ReviewAction action;
  final String? correctedCategory;
  final Decimal? correctedAmount;
}

class TransactionReviewCubit extends Cubit<TransactionReviewState> {
  TransactionReviewCubit({
    required TransactionReviewRepository reviewRepository,
    required TransactionRepository transactionRepository,
  }) : _reviewRepo = reviewRepository,
       _txnRepo = transactionRepository,
       super(const TransactionReviewState());

  final TransactionReviewRepository _reviewRepo;
  final TransactionRepository _txnRepo;

  static const undoWindow = Duration(seconds: 5);
  static const _loadMoreThreshold = 10;

  /// The queued API call waiting for the undo window to close.
  _PendingReview? _pendingReview;
  Timer? _undoTimer;

  /// Fetches pending review items and categories.
  Future<void> load() async {
    emit(
      state.copyWith(
        status: TransactionReviewStatus.loading,
        errorMessage: null,
      ),
    );

    try {
      final results = await Future.wait([
        _reviewRepo.fetchTransactionReview(),
        _txnRepo.fetchCategories(),
      ]);
      if (isClosed) return;

      final page = results[0] as TransactionPage;
      final categories = results[1] as List<TransactionCategory>;

      emit(
        state.copyWith(
          status: TransactionReviewStatus.loaded,
          transactions: page.transactions,
          sessionTotal: page.total,
          cursor: page.cursor,
          hasMore: page.hasMore,
          reviewedCount: 0,
          categories: categories,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to load transaction review', e);
      emit(
        state.copyWith(
          status: TransactionReviewStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  /// Load next page and append to queue. Mirrors TransactionListCubit.loadMore().
  Future<void> loadMore() async {
    if (!state.hasMore || state.isLoadingMore || state.cursor == null) return;

    emit(state.copyWith(isLoadingMore: true));
    try {
      final page = await _reviewRepo.fetchTransactionReview(
        cursor: state.cursor,
      );
      if (isClosed) return;
      emit(
        state.copyWith(
          transactions: [...state.transactions, ...page.transactions],
          cursor: page.cursor,
          hasMore: page.hasMore,
          isLoadingMore: false,
        ),
      );
    } on ApiException catch (e) {
      AppLogger.error('Failed to load more transaction review', e);
      if (!isClosed) emit(state.copyWith(isLoadingMore: false));
    }
  }

  /// Enters edit mode.
  void startEditing() {
    emit(state.copyWith(isEditing: true));
  }

  /// Exits edit mode, keeping edits in state for the next swipe.
  void finishEditing() {
    emit(state.copyWith(isEditing: false));
  }

  /// Exits edit mode and discards all edits.
  void cancelEditing() {
    emit(
      state.copyWith(
        isEditing: false,
        editedCategory: null,
        editedAmount: null,
      ),
    );
  }

  void updateCategory(String value) {
    emit(state.copyWith(editedCategory: value));
  }

  void updateAmount(String value) {
    final parsed = Decimal.tryParse(value);
    emit(state.copyWith(editedAmount: parsed));
  }

  /// Approves the current transaction. Uses "correct" action if edits were made.
  void approveCurrentTransaction() {
    final action = state.hasEdits ? ReviewAction.correct : ReviewAction.approve;
    _swipeCurrent(
      action: action,
      correctedCategory: state.editedCategory,
      correctedAmount: state.editedAmount,
    );
  }

  /// Rejects the current transaction.
  void rejectCurrentTransaction() {
    _swipeCurrent(action: ReviewAction.reject);
  }

  void _swipeCurrent({
    required ReviewAction action,
    String? correctedCategory,
    Decimal? correctedAmount,
  }) {
    final transaction = state.currentTransaction;
    if (transaction == null) return;

    // If there's a pending review from a previous swipe, flush it silently.
    _flushPendingReview(silent: true);

    // Queue the new review.
    _pendingReview = _PendingReview(
      transactionId: transaction.id,
      action: action,
      correctedCategory: correctedCategory,
      correctedAmount: correctedAmount,
    );

    final updatedList = List<Transaction>.from(state.transactions)..removeAt(0);

    // Start the undo countdown — auto-flushes when it expires.
    _undoTimer?.cancel();
    _undoTimer = Timer(undoWindow, clearUndo);

    emit(
      state.copyWith(
        transactions: updatedList,
        reviewedCount: state.reviewedCount + 1,
        isEditing: false,
        editedCategory: null,
        editedAmount: null,
        undoTransaction: transaction,
        undoAction: switch (action) {
          ReviewAction.approve => 'approved',
          ReviewAction.correct => 'corrected',
          ReviewAction.reject => 'rejected',
        },
      ),
    );

    if (updatedList.length <= _loadMoreThreshold) loadMore();
  }

  /// Called when the user taps Undo — cancels the pending API call
  /// and re-inserts the transaction.
  void undoLastAction() {
    final transaction = state.undoTransaction;
    if (transaction == null) return;

    // Cancel the pending API call and timer.
    _undoTimer?.cancel();
    _pendingReview = null;

    final restored = List<Transaction>.from(state.transactions)
      ..insert(0, transaction);

    emit(
      state.copyWith(
        transactions: restored,
        reviewedCount: (state.reviewedCount - 1).clamp(0, state.sessionTotal),
        undoTransaction: null,
        undoAction: null,
      ),
    );
  }

  /// Called when the undo snackbar expires — fires the queued API call.
  void clearUndo() {
    emit(state.copyWith(undoTransaction: null, undoAction: null));
    _flushPendingReview();
  }

  /// Sends the pending review to the API if one is queued.
  /// When [silent] is true, errors are logged but not emitted to state.
  Future<void> _flushPendingReview({bool silent = false}) async {
    final pending = _pendingReview;
    if (pending == null) return;
    _pendingReview = null;

    try {
      await _reviewRepo.submitReview(
        pending.transactionId,
        action: pending.action,
        correctedCategory: pending.correctedCategory,
        correctedAmount: pending.correctedAmount,
      );
    } on ApiException catch (e) {
      AppLogger.error('Failed to submit review', e);
      if (!silent && !isClosed) {
        emit(state.copyWith(errorMessage: e.message));
      }
    }
  }

  @override
  Future<void> close() async {
    _undoTimer?.cancel();
    await _flushPendingReview(silent: true);
    return super.close();
  }
}
