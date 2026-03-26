import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';

class DashboardRepository {
  DashboardRepository({required Dio dio}) : _dio = dio;

  final Dio _dio;

  /// GET /dashboard/overview
  Future<DashboardOverview> fetchOverview() async {
    try {
      final response = await _dio.get(ApiEndpoints.dashboardOverview);
      return DashboardOverview.fromJson(response.data as Map<String, dynamic>);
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
