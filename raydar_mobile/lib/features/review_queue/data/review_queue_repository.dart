import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';

class ReviewQueueRepository {
  ReviewQueueRepository({required Dio dio}) : _dio = dio;

  final Dio _dio;

  /// GET /transactions/review-queue
  Future<TransactionPage> fetchReviewQueue({
    String? cursor,
    int limit = 50,
  }) async {
    try {
      final queryParams = <String, dynamic>{'limit': limit};
      if (cursor != null) queryParams['cursor'] = cursor;

      final response = await _dio.get(
        ApiEndpoints.reviewQueue,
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

  /// POST /transactions/{id}/review
  Future<void> submitReview(
    String transactionId, {
    required String reviewStatus,
    String? correctedCategory,
    double? correctedAmount,
    String? correctedMerchant,
  }) async {
    try {
      final body = <String, dynamic>{'review_status': reviewStatus};
      if (correctedCategory != null) {
        body['corrected_category'] = correctedCategory;
      }
      if (correctedAmount != null) {
        body['corrected_amount'] = correctedAmount;
      }
      if (correctedMerchant != null) {
        body['corrected_merchant'] = correctedMerchant;
      }

      await _dio.post(
        ApiEndpoints.transactionReview(transactionId),
        data: body,
      );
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
