import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/analytics/activation_tracker.dart';
import 'package:raydar_mobile/core/conversion/conversion.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_list_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';

class TransactionListCubit extends Cubit<TransactionListState> {
  TransactionListCubit({
    required TransactionRepository repository,
    required SenderRepository senderRepository,
    required ConversionEventBus conversionBus,
    required AppEventBus appEventBus,
    required ActivationTracker activationTracker,
  }) : _repo = repository,
       _senderRepo = senderRepository,
       _conversionBus = conversionBus,
       _activationTracker = activationTracker,
       super(const TransactionListState()) {
    _appEventSub = appEventBus.on<AppEvent>().listen((event) {
      if (event is TransactionUpdatedEvent) {
        _onTransactionUpdated(event.transaction);
      } else if (event is DataRefreshRequestedEvent) {
        refresh();
      }
    });
  }

  void _onTransactionUpdated(Transaction updatedTxn) {
    if (state.transactions.isEmpty) return;

    final index = state.transactions.indexWhere((t) => t.id == updatedTxn.id);
    if (index != -1) {
      final updatedList = List<Transaction>.from(state.transactions);
      updatedList[index] = updatedTxn;

      emit(state.copyWith(transactions: updatedList));
    }
  }

  final TransactionRepository _repo;
  final SenderRepository _senderRepo;
  final ConversionEventBus _conversionBus;
  final ActivationTracker _activationTracker;
  StreamSubscription<AppEvent>? _appEventSub;
  Timer? _debounce;

  /// Incremented on every new search/filter load to discard stale responses.
  int _generation = 0;

  @override
  Future<void> close() {
    _appEventSub?.cancel();
    _debounce?.cancel();
    return super.close();
  }

  /// Fetches categories and senders for the filter sheet. Best-effort.
  Future<void> loadFilterData() async {
    try {
      final results = await Future.wait([
        _repo.fetchCategories(),
        _senderRepo.fetchSenders(),
      ]);
      if (isClosed) return;
      emit(
        state.copyWith(
          categories: results[0] as List<TransactionCategory>,
          senders: results[1] as List<Sender>,
        ),
      );
    } catch (e) {
      AppLogger.warning('Failed to load filter data: $e');
    }
  }

  /// Fetches a page from the correct endpoint based on current state.
  Future<TransactionPage> _fetchPage({String? cursor}) {
    final f = state.filters;
    if (state.isSearching) {
      return _repo.searchTransactions(
        query: state.searchQuery,
        cursor: cursor,
        senderId: f.senderId,
        category: f.category,
        dateFrom: f.dateFrom,
        dateTo: f.dateTo,
        minAmount: f.minAmount,
        maxAmount: f.maxAmount,
      );
    }
    return _repo.fetchTransactions(
      cursor: cursor,
      senderId: f.senderId,
      category: f.category,
      dateFrom: f.dateFrom,
      dateTo: f.dateTo,
      minAmount: f.minAmount,
      maxAmount: f.maxAmount,
    );
  }

  /// Base-currency symbol off the first converted row; null keeps the current one.
  String? _baseCurrencySymbol(List<Transaction> transactions) {
    for (final t in transactions) {
      if (t.convertedSymbol != null) return t.convertedSymbol;
    }
    return null;
  }

  /// Initial load — shows spinner, clears list. Used for first load and filter changes.
  Future<void> loadTransactions() async {
    final gen = ++_generation;
    emit(
      state.copyWith(
        status: TransactionListStatus.loading,
        transactions: [],
        cursor: null,
        hasMore: true,
        isLoadingMore: false,
        errorMessage: null,
      ),
    );

    try {
      final page = await _fetchPage();
      if (isClosed || gen != _generation) return;

      emit(
        state.copyWith(
          status: TransactionListStatus.loaded,
          transactions: page.transactions,
          cursor: page.cursor,
          hasMore: page.hasMore,
          currencySymbol: _baseCurrencySymbol(page.transactions),
        ),
      );
      // Publish page-level counts for conversion triggers.
      _conversionBus.emit(
        TransactionsLoaded(
          recurringCount: page.transactions
              .where((t) => t.isRecurring == true)
              .length,
        ),
      );
      if (page.transactions.isNotEmpty) {
        unawaited(_activationTracker.trackFirstTransactionSeen());
      }
    } on ApiException catch (e) {
      if (isClosed || gen != _generation) return;
      AppLogger.error('Failed to load transactions', e);
      emit(
        state.copyWith(
          status: TransactionListStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  /// Pull-to-refresh — doesn't show skeleton, keeps existing data on error.
  Future<void> refresh() async {
    final gen = ++_generation;
    // Invalidates any in-flight loadMore, which can no longer clear its own flag.
    if (state.isLoadingMore) emit(state.copyWith(isLoadingMore: false));
    try {
      final page = await _fetchPage();
      if (isClosed || gen != _generation) return;

      emit(
        state.copyWith(
          status: TransactionListStatus.loaded,
          transactions: page.transactions,
          cursor: page.cursor,
          hasMore: page.hasMore,
          errorMessage: null,
          currencySymbol: _baseCurrencySymbol(page.transactions),
        ),
      );
    } on ApiException catch (e) {
      if (isClosed || gen != _generation) return;
      AppLogger.error('Failed to refresh transactions', e);
      emit(state.copyWith(errorMessage: e.message));
    }
  }

  /// Load next page — appends to existing list.
  Future<void> loadMore() async {
    if (!state.hasMore || state.isLoadingMore || state.cursor == null) return;

    final gen = _generation;
    emit(state.copyWith(isLoadingMore: true));

    try {
      final page = await _fetchPage(cursor: state.cursor);
      if (isClosed || gen != _generation) return;
      emit(
        state.copyWith(
          transactions: [...state.transactions, ...page.transactions],
          cursor: page.cursor,
          hasMore: page.hasMore,
          isLoadingMore: false,
          currencySymbol: _baseCurrencySymbol(page.transactions),
        ),
      );
    } on ApiException catch (e) {
      if (isClosed || gen != _generation) return;
      AppLogger.error('Failed to load more transactions', e);
      emit(state.copyWith(isLoadingMore: false, errorMessage: e.message));
    }
  }

  /// Debounced search — keeps existing results visible while loading.
  void searchChanged(String query) {
    _debounce?.cancel();

    if (query.isEmpty && state.searchQuery.isNotEmpty) {
      emit(state.copyWith(searchQuery: ''));
      loadTransactions();
      return;
    }

    _debounce = Timer(const Duration(milliseconds: 400), () {
      if (isClosed) return;
      emit(state.copyWith(searchQuery: query));
      // Use refresh-style load: keeps current results visible, no spinner.
      // Generation counter discards stale responses from prior searches.
      refresh();
    });
  }

  /// Apply new filters — resets list and loads from scratch.
  void applyFilters(TransactionFilters filters) {
    emit(state.copyWith(filters: filters));
    loadTransactions();
  }

  /// Reset all filters.
  void clearFilters() {
    emit(state.copyWith(filters: const TransactionFilters()));
    loadTransactions();
  }

  /// Remove individual filters.
  void removeSenderFilter() {
    applyFilters(state.filters.copyWith(clearSender: true));
  }

  void removeCategoryFilter() {
    applyFilters(state.filters.copyWith(clearCategory: true));
  }

  void removeDateRangeFilter() {
    applyFilters(state.filters.copyWith(clearDateRange: true));
  }

  void removeAmountRangeFilter() {
    applyFilters(state.filters.copyWith(clearAmountRange: true));
  }
}
