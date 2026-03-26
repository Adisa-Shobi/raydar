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
    try {
      final queryParams = <String, dynamic>{'limit': limit};
      if (cursor != null) queryParams['cursor'] = cursor;
      if (senderId != null) queryParams['sender_id'] = senderId;
      if (category != null) queryParams['category'] = category;
      if (dateFrom != null) {
        queryParams['date_from'] = dateFrom.toIso8601String();
      }
      if (dateTo != null) {
        queryParams['date_to'] = dateTo.toIso8601String();
      }
      if (minAmount != null) queryParams['min_amount'] = minAmount;
      if (maxAmount != null) queryParams['max_amount'] = maxAmount;

      final response = await _dio.get(
        ApiEndpoints.transactions,
        queryParameters: queryParams,
      );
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
    try {
      final queryParams = <String, dynamic>{'q': query, 'limit': limit};
      if (cursor != null) queryParams['cursor'] = cursor;
      if (senderId != null) queryParams['sender_id'] = senderId;
      if (category != null) queryParams['category'] = category;
      if (dateFrom != null) {
        queryParams['date_from'] = dateFrom.toIso8601String();
      }
      if (dateTo != null) {
        queryParams['date_to'] = dateTo.toIso8601String();
      }
      if (minAmount != null) queryParams['min_amount'] = minAmount;
      if (maxAmount != null) queryParams['max_amount'] = maxAmount;

      final response = await _dio.get(
        ApiEndpoints.transactionSearch,
        queryParameters: queryParams,
      );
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
