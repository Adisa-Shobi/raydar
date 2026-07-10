import 'package:bloc_test/bloc_test.dart';
import 'package:decimal/decimal.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/transaction_review/cubit/transaction_review_cubit.dart';
import 'package:raydar_mobile/features/transaction_review/cubit/transaction_review_state.dart';
import 'package:raydar_mobile/features/transaction_review/data/transaction_review_repository.dart';

import '../../../helpers/mocks.dart';

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

final _txn1 = Transaction(
  id: 'pending-1',
  merchantName: 'Shell',
  category: 'Transport',
  amount: Decimal.parse('45.00'),
  originalCurrency: 'USD',
  confidenceScore: 0.45,
  transactionDate: DateTime(2025, 1, 1),
  reviewStatus: 'pending',
);

final _txn2 = Transaction(
  id: 'pending-2',
  merchantName: 'Amazon',
  category: 'Shopping',
  amount: Decimal.parse('120.00'),
  originalCurrency: 'USD',
  confidenceScore: 0.52,
  transactionDate: DateTime(2025, 1, 2),
  reviewStatus: 'pending',
);

final _txn3 = Transaction(
  id: 'pending-3',
  merchantName: 'Uber',
  category: 'Transport',
  amount: Decimal.parse('18.00'),
  originalCurrency: 'USD',
  confidenceScore: 0.38,
  transactionDate: DateTime(2025, 1, 3),
  reviewStatus: 'pending',
);

/// First page — 3 items, no more pages.
final _page = TransactionPage(
  transactions: [_txn1, _txn2, _txn3],
  cursor: 'cursor-1',
  hasMore: false,
  limit: 50,
  total: 3,
);

/// Second / last page — 1 item.
final _nextPage = TransactionPage(
  transactions: [_txn3],
  cursor: null,
  hasMore: false,
  limit: 50,
  total: 5,
);

/// Builds a list of [n] generic pending transactions for threshold tests.
List<Transaction> _makePending(int n) => List.generate(
  n,
  (i) => Transaction(
    id: 'gen-$i',
    category: 'Other',
    amount: Decimal.parse('10.0'),
    originalCurrency: 'USD',
    confidenceScore: 0.5,
    transactionDate: DateTime(2025, 1, i + 1),
    reviewStatus: 'pending',
  ),
);

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

/// Stubs submitReview to succeed for any arguments.
void _stubSubmit(MockTransactionReviewRepository repo) {
  when(
    () => repo.submitReview(
      any(),
      action: any(named: 'action'),
      correctedCategory: any(named: 'correctedCategory'),
      correctedAmount: any(named: 'correctedAmount'),
    ),
  ).thenAnswer((_) async {});
}

/// Stubs fetchTransactionReview to return [page] for any cursor.
void _stubFetch(MockTransactionReviewRepository repo, TransactionPage page) {
  when(
    () => repo.fetchTransactionReview(
      cursor: any(named: 'cursor'),
      limit: any(named: 'limit'),
    ),
  ).thenAnswer((_) async => page);
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

void main() {
  setUpAll(() {
    registerFallbackValue(ReviewAction.approve);
  });

  late MockTransactionReviewRepository reviewRepo;
  late MockTransactionRepository txnRepo;

  setUp(() {
    reviewRepo = MockTransactionReviewRepository();
    txnRepo = MockTransactionRepository();
  });

  TransactionReviewCubit buildCubit() => TransactionReviewCubit(
    reviewRepository: reviewRepo,
    transactionRepository: txnRepo,
  );

  group('TransactionReviewCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, TransactionReviewStatus.initial);
      expect(cubit.state.transactions, isEmpty);
      expect(cubit.state.sessionTotal, 0);
      expect(cubit.state.cursor, isNull);
      expect(cubit.state.hasMore, isFalse);
      expect(cubit.state.isLoadingMore, isFalse);
      expect(cubit.state.reviewedCount, 0);
      expect(cubit.state.isEditing, isFalse);
    });

    // -----------------------------------------------------------------------
    group('load', () {
      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'emits [loading, loaded] with transactions, pagination and categories',
        setUp: () {
          _stubFetch(reviewRepo, _page);
          when(
            () => txnRepo.fetchCategories(),
          ).thenAnswer((_) async => testCategories);
        },
        build: buildCubit,
        act: (cubit) => cubit.load(),
        expect: () => [
          isA<TransactionReviewState>().having(
            (s) => s.status,
            'status',
            TransactionReviewStatus.loading,
          ),
          isA<TransactionReviewState>()
              .having((s) => s.status, 'status', TransactionReviewStatus.loaded)
              .having((s) => s.transactions, 'transactions', [
                _txn1,
                _txn2,
                _txn3,
              ])
              .having((s) => s.sessionTotal, 'sessionTotal', 3)
              .having((s) => s.cursor, 'cursor', 'cursor-1')
              .having((s) => s.hasMore, 'hasMore', isFalse)
              .having((s) => s.reviewedCount, 'reviewedCount', 0)
              .having((s) => s.categories, 'categories', testCategories),
        ],
      );

      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'emits [loading, failure] on API error',
        setUp: () {
          when(
            () => reviewRepo.fetchTransactionReview(
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
            ),
          ).thenThrow(
            const ApiException(code: 'SERVER', message: 'Server error'),
          );
          when(
            () => txnRepo.fetchCategories(),
          ).thenAnswer((_) async => testCategories);
        },
        build: buildCubit,
        act: (cubit) => cubit.load(),
        expect: () => [
          isA<TransactionReviewState>().having(
            (s) => s.status,
            'status',
            TransactionReviewStatus.loading,
          ),
          isA<TransactionReviewState>()
              .having(
                (s) => s.status,
                'status',
                TransactionReviewStatus.failure,
              )
              .having((s) => s.errorMessage, 'errorMessage', 'Server error'),
        ],
      );

      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'resets reviewedCount to 0 on reload',
        setUp: () {
          _stubFetch(reviewRepo, _page);
          when(
            () => txnRepo.fetchCategories(),
          ).thenAnswer((_) async => testCategories);
        },
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: [_txn1],
          reviewedCount: 5,
          sessionTotal: 6,
        ),
        act: (cubit) => cubit.load(),
        expect: () => [
          isA<TransactionReviewState>().having(
            (s) => s.status,
            'status',
            TransactionReviewStatus.loading,
          ),
          isA<TransactionReviewState>().having(
            (s) => s.reviewedCount,
            'reviewedCount',
            0,
          ),
        ],
      );
    });

    // -----------------------------------------------------------------------
    group('loadMore', () {
      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'appends next page, updates cursor and hasMore, preserves sessionTotal',
        setUp: () {
          when(
            () => reviewRepo.fetchTransactionReview(
              cursor: 'cursor-next',
              limit: any(named: 'limit'),
            ),
          ).thenAnswer((_) async => _nextPage);
        },
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: [_txn1, _txn2],
          cursor: 'cursor-next',
          hasMore: true,
          sessionTotal: 5,
        ),
        act: (cubit) => cubit.loadMore(),
        expect: () => [
          isA<TransactionReviewState>().having(
            (s) => s.isLoadingMore,
            'isLoadingMore',
            isTrue,
          ),
          isA<TransactionReviewState>()
              .having((s) => s.isLoadingMore, 'isLoadingMore', isFalse)
              .having((s) => s.transactions, 'transactions', [
                _txn1,
                _txn2,
                _txn3,
              ])
              .having((s) => s.cursor, 'cursor', isNull)
              .having((s) => s.hasMore, 'hasMore', isFalse)
              .having((s) => s.sessionTotal, 'sessionTotal', 5),
        ],
      );

      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'does nothing when hasMore is false',
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: [_txn1],
          hasMore: false,
          cursor: 'cursor-next',
        ),
        act: (cubit) => cubit.loadMore(),
        expect: () => [],
      );

      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'does nothing when cursor is null',
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: [_txn1],
          hasMore: true,
        ),
        act: (cubit) => cubit.loadMore(),
        expect: () => [],
      );

      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'does nothing when already loading more',
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: [_txn1],
          hasMore: true,
          cursor: 'cursor-next',
          isLoadingMore: true,
        ),
        act: (cubit) => cubit.loadMore(),
        expect: () => [],
      );
    });

    // -----------------------------------------------------------------------
    group('approveCurrentTransaction', () {
      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'removes card, increments reviewedCount, stores undo with action=approved',
        setUp: () => _stubSubmit(reviewRepo),
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: _makePending(15), // above threshold — no loadMore
          sessionTotal: 15,
          reviewedCount: 0,
        ),
        act: (cubit) => cubit.approveCurrentTransaction(),
        expect: () => [
          isA<TransactionReviewState>()
              .having((s) => s.transactions.length, 'length', 14)
              .having((s) => s.reviewedCount, 'reviewedCount', 1)
              .having((s) => s.undoTransaction?.id, 'undoTransaction', 'gen-0')
              .having((s) => s.undoAction, 'undoAction', 'approved'),
        ],
      );

      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'uses correct action and shows corrected when edits exist',
        setUp: () => _stubSubmit(reviewRepo),
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: _makePending(15),
          sessionTotal: 15,
          editedCategory: 'Shopping',
          editedAmount: Decimal.parse('50.0'),
        ),
        act: (cubit) => cubit.approveCurrentTransaction(),
        expect: () => [
          isA<TransactionReviewState>()
              .having((s) => s.undoAction, 'undoAction', 'corrected')
              .having((s) => s.editedCategory, 'editedCategory', isNull)
              .having((s) => s.editedAmount, 'editedAmount', isNull),
        ],
      );
    });

    // -----------------------------------------------------------------------
    group('rejectCurrentTransaction', () {
      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'removes card and sets undoAction to rejected',
        setUp: () => _stubSubmit(reviewRepo),
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: _makePending(15),
          sessionTotal: 15,
        ),
        act: (cubit) => cubit.rejectCurrentTransaction(),
        expect: () => [
          isA<TransactionReviewState>()
              .having((s) => s.transactions.length, 'length', 14)
              .having((s) => s.undoAction, 'undoAction', 'rejected'),
        ],
      );
    });

    // -----------------------------------------------------------------------
    group('undoLastAction', () {
      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'restores card to front, decrements reviewedCount, clears undo fields',
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: [_txn2, _txn3],
          sessionTotal: 3,
          reviewedCount: 1,
          undoTransaction: _txn1,
          undoAction: 'approved',
        ),
        act: (cubit) => cubit.undoLastAction(),
        expect: () => [
          isA<TransactionReviewState>()
              .having((s) => s.transactions, 'transactions', [
                _txn1,
                _txn2,
                _txn3,
              ])
              .having((s) => s.reviewedCount, 'reviewedCount', 0)
              .having((s) => s.undoTransaction, 'undoTransaction', isNull)
              .having((s) => s.undoAction, 'undoAction', isNull),
        ],
      );

      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'does nothing when there is no pending undo',
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: [_txn1],
        ),
        act: (cubit) => cubit.undoLastAction(),
        expect: () => [],
      );
    });

    // -----------------------------------------------------------------------
    group('clearUndo', () {
      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'submits approve review for the swiped transaction',
        setUp: () => _stubSubmit(reviewRepo),
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: _makePending(15),
          sessionTotal: 15,
        ),
        act: (cubit) async {
          cubit.approveCurrentTransaction();
          cubit.clearUndo();
          await Future.delayed(Duration.zero);
        },
        verify: (_) {
          verify(
            () => reviewRepo.submitReview(
              'gen-0',
              action: ReviewAction.approve,
              correctedCategory: any(named: 'correctedCategory'),
              correctedAmount: any(named: 'correctedAmount'),
            ),
          ).called(1);
        },
      );

      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'submits correct review with edited category and amount',
        setUp: () => _stubSubmit(reviewRepo),
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: _makePending(15),
          sessionTotal: 15,
          editedCategory: 'Dining',
          editedAmount: Decimal.parse('99.0'),
        ),
        act: (cubit) async {
          cubit
              .approveCurrentTransaction(); // hasEdits=true → ReviewAction.correct
          cubit.clearUndo();
          await Future.delayed(Duration.zero);
        },
        verify: (_) {
          verify(
            () => reviewRepo.submitReview(
              'gen-0',
              action: ReviewAction.correct,
              correctedCategory: 'Dining',
              correctedAmount: Decimal.parse('99.0'),
            ),
          ).called(1);
        },
      );
    });

    // -----------------------------------------------------------------------
    group('swipe interactions', () {
      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'second swipe flushes first pending review before queueing next',
        setUp: () => _stubSubmit(reviewRepo),
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: _makePending(15),
          sessionTotal: 15,
        ),
        act: (cubit) async {
          cubit.approveCurrentTransaction(); // gen-0 → pending
          cubit
              .rejectCurrentTransaction(); // gen-1 → flushes gen-0, gen-1 pending
          await Future.delayed(Duration.zero);
        },
        verify: (_) {
          verify(
            () => reviewRepo.submitReview(
              'gen-0',
              action: ReviewAction.approve,
              correctedCategory: any(named: 'correctedCategory'),
              correctedAmount: any(named: 'correctedAmount'),
            ),
          ).called(1);
        },
      );

      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'reviewedCount stays consistent through undo then re-swipe',
        setUp: () => _stubSubmit(reviewRepo),
        build: buildCubit,
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: [_txn1, _txn2],
          sessionTotal: 2,
          reviewedCount: 0,
        ),
        act: (cubit) {
          cubit.approveCurrentTransaction(); // reviewedCount → 1
          cubit.undoLastAction(); // reviewedCount → 0
          cubit.approveCurrentTransaction(); // reviewedCount → 1
        },
        expect: () => [
          isA<TransactionReviewState>() // after first swipe
              .having((s) => s.reviewedCount, 'reviewedCount', 1)
              .having((s) => s.transactions.length, 'length', 1),
          isA<TransactionReviewState>() // after undo
              .having((s) => s.reviewedCount, 'reviewedCount', 0)
              .having((s) => s.transactions.length, 'length', 2),
          isA<TransactionReviewState>() // after re-swipe
              .having((s) => s.reviewedCount, 'reviewedCount', 1)
              .having((s) => s.transactions.length, 'length', 1),
        ],
      );

      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'triggers loadMore when buffer reaches threshold after swipe',
        setUp: () {
          _stubSubmit(reviewRepo);
          when(
            () => reviewRepo.fetchTransactionReview(
              cursor: 'cursor-1',
              limit: any(named: 'limit'),
            ),
          ).thenAnswer((_) async => _nextPage);
        },
        build: buildCubit,
        // 11 items — swiping one leaves 10, which equals the threshold of 10
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: _makePending(11),
          hasMore: true,
          cursor: 'cursor-1',
          sessionTotal: 15,
        ),
        act: (cubit) => cubit.approveCurrentTransaction(),
        wait: const Duration(milliseconds: 100),
        verify: (_) {
          verify(
            () => reviewRepo.fetchTransactionReview(
              cursor: 'cursor-1',
              limit: any(named: 'limit'),
            ),
          ).called(1);
        },
      );

      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'does not trigger loadMore when buffer stays above threshold',
        setUp: () => _stubSubmit(reviewRepo),
        build: buildCubit,
        // 12 items — swiping one leaves 11, which is above the threshold of 10
        seed: () => TransactionReviewState(
          status: TransactionReviewStatus.loaded,
          transactions: _makePending(12),
          hasMore: true,
          cursor: 'cursor-1',
          sessionTotal: 15,
        ),
        act: (cubit) => cubit.approveCurrentTransaction(),
        verify: (_) {
          verifyNever(
            () => reviewRepo.fetchTransactionReview(
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
            ),
          );
        },
      );
    });

    // -----------------------------------------------------------------------
    group('edit mode', () {
      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'cancelEditing clears edits and exits edit mode',
        build: buildCubit,
        seed: () => TransactionReviewState(
          isEditing: true,
          editedCategory: 'Transport',
          editedAmount: Decimal.parse('55.0'),
        ),
        act: (cubit) => cubit.cancelEditing(),
        expect: () => [
          isA<TransactionReviewState>()
              .having((s) => s.isEditing, 'isEditing', isFalse)
              .having((s) => s.editedCategory, 'editedCategory', isNull)
              .having((s) => s.editedAmount, 'editedAmount', isNull),
        ],
      );

      blocTest<TransactionReviewCubit, TransactionReviewState>(
        'finishEditing exits edit mode and preserves edits',
        build: buildCubit,
        seed: () => TransactionReviewState(
          isEditing: true,
          editedCategory: 'Transport',
          editedAmount: Decimal.parse('55.0'),
        ),
        act: (cubit) => cubit.finishEditing(),
        expect: () => [
          isA<TransactionReviewState>()
              .having((s) => s.isEditing, 'isEditing', isFalse)
              .having((s) => s.editedCategory, 'editedCategory', 'Transport')
              .having(
                (s) => s.editedAmount,
                'editedAmount',
                Decimal.parse('55.0'),
              ),
        ],
      );
    });
  });
}
