import 'package:decimal/decimal.dart';
import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';

enum ReviewAction {
  approve('approve'),
  correct('correct'),
  reject('reject');

  const ReviewAction(this.value);
  final String value;
}

class TransactionReviewRepository {
  TransactionReviewRepository({required Dio dio}) : _dio = dio;

  final Dio _dio;

  /// GET /transactions/review-queue
  Future<TransactionPage> fetchTransactionReview({
    String? cursor,
    int limit = 50,
  }) async {
    try {
      final queryParams = <String, dynamic>{'limit': limit};
      if (cursor != null) queryParams['cursor'] = cursor;

      final response = await _dio.get(
        ApiEndpoints.transactionReviewList,
        queryParameters: queryParams,
      );
      return TransactionPage.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    } catch (e, st) {
      AppLogger.error('Unexpected error in fetchTransactionReview', e, st);
      throw const ApiException(
        code: 'PARSE_ERROR',
        message: 'Something went wrong. Please try again.',
      );
    }
  }

  /// POST /transactions/{id}/review
  Future<void> submitReview(
    String transactionId, {
    required ReviewAction action,
    String? correctedCategory,
    Decimal? correctedAmount,
  }) async {
    try {
      final body = <String, dynamic>{'action': action.value};
      if (correctedCategory != null) {
        body['corrected_category'] = correctedCategory;
      }
      if (correctedAmount != null) {
        body['corrected_amount'] = correctedAmount.toString();
      }

      await _dio.post(
        ApiEndpoints.transactionReview(transactionId),
        data: body,
      );
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    } catch (e, st) {
      AppLogger.error('Unexpected error in submitReview', e, st);
      throw const ApiException(
        code: 'PARSE_ERROR',
        message: 'Something went wrong. Please try again.',
      );
    }
  }
}
