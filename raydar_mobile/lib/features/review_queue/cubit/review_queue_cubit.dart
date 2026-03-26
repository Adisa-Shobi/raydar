import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/review_queue/cubit/review_queue_state.dart';
import 'package:raydar_mobile/features/review_queue/data/review_queue_repository.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';

class ReviewQueueCubit extends Cubit<ReviewQueueState> {
  ReviewQueueCubit({
    required ReviewQueueRepository reviewRepository,
    required TransactionRepository transactionRepository,
  }) : _reviewRepo = reviewRepository,
       _txnRepo = transactionRepository,
       super(const ReviewQueueState());

  final ReviewQueueRepository _reviewRepo;
  final TransactionRepository _txnRepo;

  /// Fetches pending review items and categories.
  Future<void> loadQueue() async {
    emit(state.copyWith(status: ReviewQueueStatus.loading));

    try {
      final results = await Future.wait([
        _reviewRepo.fetchReviewQueue(),
        _txnRepo.fetchCategories(),
      ]);
      if (isClosed) return;

      final page = results[0] as TransactionPage;
      final categories = results[1] as List<TransactionCategory>;

      emit(
        state.copyWith(
          status: ReviewQueueStatus.loaded,
          transactions: page.transactions,
          initialCount: page.transactions.length,
          categories: categories,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to load review queue', e);
      emit(
        state.copyWith(
          status: ReviewQueueStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  /// Toggles edit mode on the current card.
  void toggleEdit() {
    if (state.isEditing) {
      // Exit edit mode — clear edits.
      emit(
        state.copyWith(
          isEditing: false,
          editedMerchant: null,
          editedCategory: null,
          editedAmount: null,
        ),
      );
    } else {
      emit(state.copyWith(isEditing: true));
    }
  }

  void updateMerchant(String value) {
    emit(state.copyWith(editedMerchant: value));
  }

  void updateCategory(String value) {
    emit(state.copyWith(editedCategory: value));
  }

  void updateAmount(String value) {
    final parsed = double.tryParse(value);
    emit(state.copyWith(editedAmount: parsed));
  }

  /// Approves the current transaction. Status is "corrected" if edits were made.
  Future<void> approveCurrentTransaction() async {
    final reviewStatus = state.hasEdits ? 'corrected' : 'approved';
    await _submitCurrentReview(
      reviewStatus: reviewStatus,
      correctedCategory: state.editedCategory,
      correctedAmount: state.editedAmount,
      correctedMerchant: state.editedMerchant,
    );
  }

  /// Rejects the current transaction.
  Future<void> rejectCurrentTransaction() async {
    await _submitCurrentReview(reviewStatus: 'rejected');
  }

  Future<void> _submitCurrentReview({
    required String reviewStatus,
    String? correctedCategory,
    double? correctedAmount,
    String? correctedMerchant,
  }) async {
    final transaction = state.currentTransaction;
    if (transaction == null || state.isSubmitting) return;

    final updatedList = List<Transaction>.from(state.transactions)..removeAt(0);

    emit(
      state.copyWith(
        transactions: updatedList,
        isEditing: false,
        editedMerchant: null,
        editedCategory: null,
        editedAmount: null,
        isSubmitting: true,
        undoTransaction: transaction,
        undoIndex: 0,
        undoAction: reviewStatus == 'rejected' ? 'rejected' : 'approved',
      ),
    );

    try {
      await _reviewRepo.submitReview(
        transaction.id,
        reviewStatus: reviewStatus,
        correctedCategory: correctedCategory,
        correctedAmount: correctedAmount,
        correctedMerchant: correctedMerchant,
      );
      if (isClosed) return;
      emit(state.copyWith(isSubmitting: false));
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to submit review', e);
      final restored = List<Transaction>.from(state.transactions)
        ..insert(0, transaction);
      emit(
        state.copyWith(
          transactions: restored,
          isSubmitting: false,
          errorMessage: e.message,
          undoTransaction: null,
          undoIndex: null,
          undoAction: null,
        ),
      );
    }
  }

  /// Undoes the last swipe action.
  Future<void> undoLastAction() async {
    final transaction = state.undoTransaction;
    final index = state.undoIndex;
    if (transaction == null || index == null) return;

    // Re-insert the transaction locally.
    final restored = List<Transaction>.from(state.transactions)
      ..insert(index.clamp(0, state.transactions.length), transaction);

    emit(
      state.copyWith(
        transactions: restored,
        undoTransaction: null,
        undoIndex: null,
        undoAction: null,
      ),
    );

    try {
      await _reviewRepo.submitReview(transaction.id, reviewStatus: 'pending');
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.error('Failed to undo review', e);
      // Remove the re-inserted transaction on failure.
      final reverted = List<Transaction>.from(state.transactions)
        ..remove(transaction);
      emit(state.copyWith(transactions: reverted, errorMessage: e.message));
    }
  }

  /// Clears undo state (called when snackbar expires).
  void clearUndo() {
    emit(
      state.copyWith(undoTransaction: null, undoIndex: null, undoAction: null),
    );
  }
}
