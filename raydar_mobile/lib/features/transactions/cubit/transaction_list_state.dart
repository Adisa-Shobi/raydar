import 'package:raydar_mobile/core/models/models.dart';

enum TransactionListStatus { initial, loading, loaded, failure }

class TransactionFilters {
  const TransactionFilters({
    this.senderId,
    this.senderName,
    this.category,
    this.dateFrom,
    this.dateTo,
    this.minAmount,
    this.maxAmount,
  });

  final String? senderId;
  final String? senderName;
  final String? category;
  final DateTime? dateFrom;
  final DateTime? dateTo;
  final double? minAmount;
  final double? maxAmount;

  static const empty = TransactionFilters();

  bool get isActive =>
      senderId != null ||
      category != null ||
      dateFrom != null ||
      dateTo != null ||
      minAmount != null ||
      maxAmount != null;

  int get activeCount {
    var count = 0;
    if (senderId != null) count++;
    if (category != null) count++;
    if (dateFrom != null || dateTo != null) count++;
    if (minAmount != null || maxAmount != null) count++;
    return count;
  }

  TransactionFilters copyWith({
    String? senderId,
    String? senderName,
    String? category,
    DateTime? dateFrom,
    DateTime? dateTo,
    double? minAmount,
    double? maxAmount,
    bool clearSender = false,
    bool clearCategory = false,
    bool clearDateRange = false,
    bool clearAmountRange = false,
  }) {
    return TransactionFilters(
      senderId: clearSender ? null : (senderId ?? this.senderId),
      senderName: clearSender ? null : (senderName ?? this.senderName),
      category: clearCategory ? null : (category ?? this.category),
      dateFrom: clearDateRange ? null : (dateFrom ?? this.dateFrom),
      dateTo: clearDateRange ? null : (dateTo ?? this.dateTo),
      minAmount: clearAmountRange ? null : (minAmount ?? this.minAmount),
      maxAmount: clearAmountRange ? null : (maxAmount ?? this.maxAmount),
    );
  }
}

/// Sentinel for nullable copyWith fields.
const _sentinel = Object();

class TransactionListState {
  const TransactionListState({
    this.status = TransactionListStatus.initial,
    this.transactions = const [],
    this.cursor,
    this.hasMore = true,
    this.isLoadingMore = false,
    this.searchQuery = '',
    this.filters = const TransactionFilters(),
    this.errorMessage,
    this.categories = const [],
    this.senders = const [],
    this.currencySymbol = '',
  });

  final TransactionListStatus status;
  final List<Transaction> transactions;
  final String? cursor;
  final bool hasMore;
  final bool isLoadingMore;
  final String searchQuery;
  final TransactionFilters filters;
  final String? errorMessage;
  final List<TransactionCategory> categories;
  final List<Sender> senders;

  /// Base-currency symbol from the first converted transaction; empty until loaded.
  final String currencySymbol;

  bool get isEmpty =>
      status == TransactionListStatus.loaded && transactions.isEmpty;

  bool get isSearching => searchQuery.isNotEmpty;

  TransactionListState copyWith({
    TransactionListStatus? status,
    List<Transaction>? transactions,
    Object? cursor = _sentinel,
    bool? hasMore,
    bool? isLoadingMore,
    String? searchQuery,
    TransactionFilters? filters,
    Object? errorMessage = _sentinel,
    List<TransactionCategory>? categories,
    List<Sender>? senders,
    String? currencySymbol,
  }) {
    return TransactionListState(
      status: status ?? this.status,
      transactions: transactions ?? this.transactions,
      cursor: cursor == _sentinel ? this.cursor : cursor as String?,
      hasMore: hasMore ?? this.hasMore,
      isLoadingMore: isLoadingMore ?? this.isLoadingMore,
      searchQuery: searchQuery ?? this.searchQuery,
      filters: filters ?? this.filters,
      errorMessage: errorMessage == _sentinel
          ? this.errorMessage
          : errorMessage as String?,
      categories: categories ?? this.categories,
      senders: senders ?? this.senders,
      currencySymbol: currencySymbol ?? this.currencySymbol,
    );
  }
}
