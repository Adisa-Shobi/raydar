import 'package:decimal/decimal.dart';
import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';

class TransactionRepository {
  TransactionRepository({required Dio dio}) : _dio = dio;

  final Dio _dio;

  /// GET /transaction-categories
  Future<List<TransactionCategory>> fetchCategories() async {
    try {
      final response = await _dio.get(ApiEndpoints.transactionCategories);
      final data = response.data as Map<String, dynamic>;
      return (data['categories'] as List<dynamic>)
          .map((e) => TransactionCategory.fromJson(e as Map<String, dynamic>))
          .toList();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    } catch (e) {
      throw const ApiException(
        code: 'PARSE_ERROR',
        message: 'Something went wrong. Please try again.',
      );
    }
  }

  /// GET /transactions
  Future<TransactionPage> fetchTransactions({
    String? cursor,
    int limit = 50,
    String? senderId,
    String? category,
    DateTime? dateFrom,
    DateTime? dateTo,
    double? minAmount,
    double? maxAmount,
  }) async {
    return _fetchPage(
      endpoint: ApiEndpoints.transactions,
      cursor: cursor,
      limit: limit,
      senderId: senderId,
      category: category,
      dateFrom: dateFrom,
      dateTo: dateTo,
      minAmount: minAmount,
      maxAmount: maxAmount,
    );
  }

  /// GET /transactions/{id}
  /// Response is a flat transaction object (no wrapper key).
  Future<Transaction> fetchTransaction(String id) async {
    try {
      final response = await _dio.get(ApiEndpoints.transaction(id));
      return Transaction.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    } catch (e) {
      throw const ApiException(
        code: 'PARSE_ERROR',
        message: 'Something went wrong. Please try again.',
      );
    }
  }

  /// POST /transactions/{id}/review with action: "correct"
  /// Response is a flat updated transaction object.
  /// Backend supports: corrected_category, corrected_amount, corrected_merchant.
  Future<Transaction> updateTransaction(
    String id, {
    String? correctedCategory,
    Decimal? correctedAmount,
    String? correctedMerchant,
  }) async {
    try {
      final body = <String, dynamic>{'action': 'correct'};
      if (correctedCategory != null) {
        body['corrected_category'] = correctedCategory;
      }
      if (correctedAmount != null) {
        body['corrected_amount'] = correctedAmount.toString();
      }
      if (correctedMerchant != null) {
        body['corrected_merchant'] = correctedMerchant;
      }

      final response = await _dio.post(
        ApiEndpoints.transactionReview(id),
        data: body,
      );
      return Transaction.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    } catch (e) {
      throw const ApiException(
        code: 'PARSE_ERROR',
        message: 'Something went wrong. Please try again.',
      );
    }
  }

  /// POST /transactions
  ///
  /// [clientEntryId] must be generated once per logical entry and reused on
  /// every retry — the backend dedupes on it, so a repost of the same id
  /// returns the existing row instead of creating a duplicate.
  Future<Transaction> createManualTransaction({
    required Decimal amount,
    required String clientEntryId,
    required DateTime occurredAt,
    String? category,
    String? merchant,
    String? currency,
    String? transactionType,
  }) async {
    try {
      final body = <String, dynamic>{
        'amount': amount.toString(),
        'client_entry_id': clientEntryId,
        'occurred_at': occurredAt.toUtc().toIso8601String(),
      };
      // Omitted means the account's base currency.
      if (currency != null) body['currency'] = currency;
      if (category != null) body['category'] = category;
      if (merchant != null) body['merchant'] = merchant;
      // Omitted means debit.
      if (transactionType != null) body['transaction_type'] = transactionType;

      final response = await _dio.post(ApiEndpoints.transactions, data: body);
      return Transaction.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    } catch (e) {
      throw const ApiException(
        code: 'PARSE_ERROR',
        message: 'Something went wrong. Please try again.',
      );
    }
  }

  /// GET /transactions/search
  Future<TransactionPage> searchTransactions({
    required String query,
    String? cursor,
    int limit = 50,
    String? senderId,
    String? category,
    DateTime? dateFrom,
    DateTime? dateTo,
    double? minAmount,
    double? maxAmount,
  }) async {
    return _fetchPage(
      endpoint: ApiEndpoints.transactionSearch,
      cursor: cursor,
      limit: limit,
      query: query,
      senderId: senderId,
      category: category,
      dateFrom: dateFrom,
      dateTo: dateTo,
      minAmount: minAmount,
      maxAmount: maxAmount,
    );
  }

  Future<TransactionPage> _fetchPage({
    required String endpoint,
    String? cursor,
    int limit = 50,
    String? query,
    String? senderId,
    String? category,
    DateTime? dateFrom,
    DateTime? dateTo,
    double? minAmount,
    double? maxAmount,
  }) async {
    try {
      final queryParams = <String, dynamic>{'limit': limit};
      if (query != null) queryParams['q'] = query;
      if (cursor != null) queryParams['cursor'] = cursor;
      if (senderId != null) queryParams['sender_id'] = senderId;
      if (category != null) queryParams['category'] = category;
      if (dateFrom != null) {
        queryParams['date_from'] = dateFrom.toUtc().toIso8601String();
      }
      if (dateTo != null) {
        queryParams['date_to'] = dateTo.toUtc().toIso8601String();
      }
      if (minAmount != null) queryParams['min_amount'] = minAmount;
      if (maxAmount != null) queryParams['max_amount'] = maxAmount;

      final response = await _dio.get(endpoint, queryParameters: queryParams);
      return TransactionPage.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    } catch (e) {
      throw const ApiException(
        code: 'PARSE_ERROR',
        message: 'Something went wrong. Please try again.',
      );
    }
  }
}
