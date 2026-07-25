import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';

class BudgetRepository {
  BudgetRepository({required Dio dio}) : _dio = dio;

  final Dio _dio;

  /// GET /budget/overview
  Future<BudgetOverview> fetchOverview() async {
    try {
      final response = await _dio.get(ApiEndpoints.budgetOverview);
      return BudgetOverview.fromJson(response.data as Map<String, dynamic>);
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
