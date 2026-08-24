import 'dart:async';

import 'package:bloc_test/bloc_test.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/conversion/conversion.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_list_cubit.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_list_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockTransactionRepository transactionRepo;
  late MockSenderRepository senderRepo;
  late MockConversionEventBus conversionBus;
  late MockAppEventBus appEventBus;
  late MockActivationTracker activationTracker;

  setUpAll(() {
    registerFallbackValue(const TransactionsLoaded(recurringCount: 0));
  });

  setUp(() {
    transactionRepo = MockTransactionRepository();
    senderRepo = MockSenderRepository();
    conversionBus = MockConversionEventBus();
    appEventBus = MockAppEventBus();
    activationTracker = MockActivationTracker();
    when(() => conversionBus.emit(any())).thenReturn(null);
    when(
      () => appEventBus.on<AppEvent>(),
    ).thenAnswer((_) => const Stream.empty());
    when(
      () => activationTracker.trackFirstTransactionSeen(),
    ).thenAnswer((_) async {});
  });

  TransactionListCubit buildCubit() => TransactionListCubit(
    repository: transactionRepo,
    senderRepository: senderRepo,
    conversionBus: conversionBus,
    appEventBus: appEventBus,
    activationTracker: activationTracker,
  );

  group('TransactionListCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, TransactionListStatus.initial);
      expect(cubit.state.transactions, isEmpty);
      expect(cubit.state.cursor, isNull);
      expect(cubit.state.hasMore, isTrue);
      expect(cubit.state.isLoadingMore, isFalse);
      expect(cubit.state.searchQuery, '');
      expect(cubit.state.filters.isActive, isFalse);
      expect(cubit.state.categories, isEmpty);
      expect(cubit.state.senders, isEmpty);
    });

    group('loadTransactions', () {
      blocTest<TransactionListCubit, TransactionListState>(
        'emits [loading, loaded] on success',
        setUp: () {
          when(
            () => transactionRepo.fetchTransactions(
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenAnswer((_) async => testTransactionPage);
        },
        build: buildCubit,
        act: (cubit) => cubit.loadTransactions(),
        expect: () => [
          isA<TransactionListState>()
              .having((s) => s.status, 'status', TransactionListStatus.loading)
              .having((s) => s.transactions, 'transactions', isEmpty),
          isA<TransactionListState>()
              .having((s) => s.status, 'status', TransactionListStatus.loaded)
              .having((s) => s.transactions, 'transactions', testTransactions)
              .having((s) => s.cursor, 'cursor', 'cursor-abc')
              .having((s) => s.hasMore, 'hasMore', isTrue),
        ],
        verify: (_) {
          verify(
            () => conversionBus.emit(any(that: isA<TransactionsLoaded>())),
          ).called(1);
        },
      );

      blocTest<TransactionListCubit, TransactionListState>(
        'does not emit to conversion bus on API error',
        setUp: () {
          when(
            () => transactionRepo.fetchTransactions(
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenThrow(const ApiException(code: 'NET', message: 'fail'));
        },
        build: buildCubit,
        act: (cubit) => cubit.loadTransactions(),
        verify: (_) {
          verifyNever(() => conversionBus.emit(any()));
        },
      );

      blocTest<TransactionListCubit, TransactionListState>(
        'emits [loading, failure] on API error',
        setUp: () {
          when(
            () => transactionRepo.fetchTransactions(
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenThrow(
            const ApiException(code: 'SERVER', message: 'Server error'),
          );
        },
        build: buildCubit,
        act: (cubit) => cubit.loadTransactions(),
        expect: () => [
          isA<TransactionListState>().having(
            (s) => s.status,
            'status',
            TransactionListStatus.loading,
          ),
          isA<TransactionListState>()
              .having((s) => s.status, 'status', TransactionListStatus.failure)
              .having((s) => s.errorMessage, 'errorMessage', 'Server error'),
        ],
      );

      blocTest<TransactionListCubit, TransactionListState>(
        'uses search endpoint when searchQuery is set',
        setUp: () {
          when(
            () => transactionRepo.searchTransactions(
              query: any(named: 'query'),
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenAnswer((_) async => testTransactionPage);
        },
        build: buildCubit,
        seed: () => const TransactionListState(searchQuery: 'coffee'),
        act: (cubit) => cubit.loadTransactions(),
        expect: () => [
          isA<TransactionListState>().having(
            (s) => s.status,
            'status',
            TransactionListStatus.loading,
          ),
          isA<TransactionListState>().having(
            (s) => s.status,
            'status',
            TransactionListStatus.loaded,
          ),
        ],
        verify: (_) {
          verify(
            () => transactionRepo.searchTransactions(
              query: 'coffee',
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).called(1);
          verifyNever(
            () => transactionRepo.fetchTransactions(
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          );
        },
      );
    });

    group('refresh', () {
      blocTest<TransactionListCubit, TransactionListState>(
        'emits loaded with new data without showing loading spinner',
        setUp: () {
          when(
            () => transactionRepo.fetchTransactions(
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenAnswer((_) async => testTransactionPage);
        },
        build: buildCubit,
        seed: () => TransactionListState(
          status: TransactionListStatus.loaded,
          transactions: testTransactions,
        ),
        act: (cubit) => cubit.refresh(),
        expect: () => [
          isA<TransactionListState>()
              .having((s) => s.status, 'status', TransactionListStatus.loaded)
              .having((s) => s.transactions, 'transactions', testTransactions),
        ],
        // REGRESSION GUARD: refresh/search must never emit to the conversion
        // bus — only the initial loadTransactions load does.
        verify: (_) => verifyNever(() => conversionBus.emit(any())),
      );

      blocTest<TransactionListCubit, TransactionListState>(
        'keeps existing data on error',
        setUp: () {
          when(
            () => transactionRepo.fetchTransactions(
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenThrow(
            const ApiException(code: 'NET', message: 'Network error'),
          );
        },
        build: buildCubit,
        seed: () => TransactionListState(
          status: TransactionListStatus.loaded,
          transactions: testTransactions,
        ),
        act: (cubit) => cubit.refresh(),
        expect: () => [
          isA<TransactionListState>()
              .having((s) => s.transactions, 'transactions', testTransactions)
              .having((s) => s.errorMessage, 'errorMessage', 'Network error'),
        ],
      );
    });

    group('loadMore', () {
      blocTest<TransactionListCubit, TransactionListState>(
        'appends next page to existing transactions',
        setUp: () {
          when(
            () => transactionRepo.fetchTransactions(
              cursor: 'cursor-abc',
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenAnswer((_) async => testTransactionPageLast);
        },
        build: buildCubit,
        seed: () => TransactionListState(
          status: TransactionListStatus.loaded,
          transactions: testTransactions,
          cursor: 'cursor-abc',
          hasMore: true,
        ),
        act: (cubit) => cubit.loadMore(),
        expect: () => [
          isA<TransactionListState>().having(
            (s) => s.isLoadingMore,
            'isLoadingMore',
            isTrue,
          ),
          isA<TransactionListState>()
              .having((s) => s.isLoadingMore, 'isLoadingMore', isFalse)
              .having((s) => s.transactions.length, 'count', 3)
              .having((s) => s.hasMore, 'hasMore', isFalse),
        ],
      );

      blocTest<TransactionListCubit, TransactionListState>(
        'fills in currencySymbol from a later page',
        setUp: () {
          when(
            () => transactionRepo.fetchTransactions(
              cursor: 'cursor-abc',
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenAnswer(
            (_) async => TransactionPage(
              transactions: [
                testTransactions.first.copyWith(convertedSymbol: 'KES'),
              ],
              hasMore: false,
              limit: 20,
              total: 1,
            ),
          );
        },
        build: buildCubit,
        seed: () => TransactionListState(
          status: TransactionListStatus.loaded,
          transactions: testTransactions,
          cursor: 'cursor-abc',
          hasMore: true,
        ),
        act: (cubit) => cubit.loadMore(),
        verify: (cubit) {
          expect(cubit.state.currencySymbol, 'KES');
        },
      );

      blocTest<TransactionListCubit, TransactionListState>(
        'does nothing when hasMore is false',
        build: buildCubit,
        seed: () => TransactionListState(
          status: TransactionListStatus.loaded,
          transactions: testTransactions,
          hasMore: false,
        ),
        act: (cubit) => cubit.loadMore(),
        expect: () => [],
      );

      blocTest<TransactionListCubit, TransactionListState>(
        'does nothing when cursor is null',
        build: buildCubit,
        seed: () => TransactionListState(
          status: TransactionListStatus.loaded,
          transactions: testTransactions,
          hasMore: true,
        ),
        act: (cubit) => cubit.loadMore(),
        expect: () => [],
      );

      blocTest<TransactionListCubit, TransactionListState>(
        'does nothing when already loading more',
        build: buildCubit,
        seed: () => TransactionListState(
          status: TransactionListStatus.loaded,
          transactions: testTransactions,
          cursor: 'cursor-abc',
          hasMore: true,
          isLoadingMore: true,
        ),
        act: (cubit) => cubit.loadMore(),
        expect: () => [],
      );

      blocTest<TransactionListCubit, TransactionListState>(
        'refresh clears isLoadingMore left behind by an in-flight loadMore',
        setUp: () {
          final inFlight = Completer<TransactionPage>();
          when(
            () => transactionRepo.fetchTransactions(
              cursor: 'cursor-abc',
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenAnswer((_) => inFlight.future);
          when(
            () => transactionRepo.fetchTransactions(
              cursor: null,
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenAnswer((_) async => testTransactionPage);
        },
        build: buildCubit,
        seed: () => TransactionListState(
          status: TransactionListStatus.loaded,
          transactions: testTransactions,
          cursor: 'cursor-abc',
          hasMore: true,
        ),
        act: (cubit) async {
          unawaited(cubit.loadMore()); // never resolves within this test
          await cubit.refresh();
        },
        verify: (cubit) {
          expect(cubit.state.isLoadingMore, isFalse);
        },
      );
    });

    group('searchChanged', () {
      blocTest<TransactionListCubit, TransactionListState>(
        'clears search and reloads when query is empty',
        setUp: () {
          when(
            () => transactionRepo.fetchTransactions(
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenAnswer((_) async => testTransactionPage);
        },
        build: buildCubit,
        seed: () => TransactionListState(
          status: TransactionListStatus.loaded,
          transactions: testTransactions,
          searchQuery: 'old query',
        ),
        act: (cubit) => cubit.searchChanged(''),
        expect: () => [
          isA<TransactionListState>().having(
            (s) => s.searchQuery,
            'searchQuery',
            '',
          ),
          isA<TransactionListState>().having(
            (s) => s.status,
            'status',
            TransactionListStatus.loading,
          ),
          isA<TransactionListState>().having(
            (s) => s.status,
            'status',
            TransactionListStatus.loaded,
          ),
        ],
      );
    });

    group('applyFilters', () {
      blocTest<TransactionListCubit, TransactionListState>(
        'updates filters and reloads',
        setUp: () {
          when(
            () => transactionRepo.fetchTransactions(
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: 'Food & Drink',
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenAnswer((_) async => testTransactionPage);
        },
        build: buildCubit,
        act: (cubit) => cubit.applyFilters(
          const TransactionFilters(category: 'Food & Drink'),
        ),
        expect: () => [
          isA<TransactionListState>().having(
            (s) => s.filters.category,
            'category',
            'Food & Drink',
          ),
          isA<TransactionListState>().having(
            (s) => s.status,
            'status',
            TransactionListStatus.loading,
          ),
          isA<TransactionListState>().having(
            (s) => s.status,
            'status',
            TransactionListStatus.loaded,
          ),
        ],
      );
    });

    group('clearFilters', () {
      blocTest<TransactionListCubit, TransactionListState>(
        'resets filters and reloads',
        setUp: () {
          when(
            () => transactionRepo.fetchTransactions(
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenAnswer((_) async => testTransactionPage);
        },
        build: buildCubit,
        seed: () => const TransactionListState(
          filters: TransactionFilters(category: 'Food & Drink'),
        ),
        act: (cubit) => cubit.clearFilters(),
        expect: () => [
          isA<TransactionListState>().having(
            (s) => s.filters.isActive,
            'isActive',
            isFalse,
          ),
          isA<TransactionListState>().having(
            (s) => s.status,
            'status',
            TransactionListStatus.loading,
          ),
          isA<TransactionListState>().having(
            (s) => s.status,
            'status',
            TransactionListStatus.loaded,
          ),
        ],
      );
    });

    group('removeFilter', () {
      blocTest<TransactionListCubit, TransactionListState>(
        'removeCategoryFilter clears category and reloads',
        setUp: () {
          when(
            () => transactionRepo.fetchTransactions(
              cursor: any(named: 'cursor'),
              limit: any(named: 'limit'),
              senderId: any(named: 'senderId'),
              category: any(named: 'category'),
              dateFrom: any(named: 'dateFrom'),
              dateTo: any(named: 'dateTo'),
              minAmount: any(named: 'minAmount'),
              maxAmount: any(named: 'maxAmount'),
            ),
          ).thenAnswer((_) async => testTransactionPage);
        },
        build: buildCubit,
        seed: () => const TransactionListState(
          filters: TransactionFilters(
            category: 'Food & Drink',
            senderId: 'sender-1',
          ),
        ),
        act: (cubit) => cubit.removeCategoryFilter(),
        expect: () => [
          isA<TransactionListState>()
              .having((s) => s.filters.category, 'category', isNull)
              .having((s) => s.filters.senderId, 'senderId', 'sender-1'),
          isA<TransactionListState>().having(
            (s) => s.status,
            'status',
            TransactionListStatus.loading,
          ),
          isA<TransactionListState>().having(
            (s) => s.status,
            'status',
            TransactionListStatus.loaded,
          ),
        ],
      );
    });

    group('loadFilterData', () {
      blocTest<TransactionListCubit, TransactionListState>(
        'fetches categories and senders',
        setUp: () {
          when(
            () => transactionRepo.fetchCategories(),
          ).thenAnswer((_) async => testCategories);
          when(
            () => senderRepo.fetchSenders(),
          ).thenAnswer((_) async => testSenders);
        },
        build: buildCubit,
        act: (cubit) => cubit.loadFilterData(),
        expect: () => [
          isA<TransactionListState>()
              .having((s) => s.categories, 'categories', testCategories)
              .having((s) => s.senders, 'senders', testSenders),
        ],
      );

      blocTest<TransactionListCubit, TransactionListState>(
        'silently handles errors',
        setUp: () {
          when(
            () => transactionRepo.fetchCategories(),
          ).thenThrow(Exception('fail'));
          when(
            () => senderRepo.fetchSenders(),
          ).thenAnswer((_) async => testSenders);
        },
        build: buildCubit,
        act: (cubit) => cubit.loadFilterData(),
        expect: () => [],
      );
    });
  });
}
