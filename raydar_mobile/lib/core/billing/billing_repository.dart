import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/billing/plus_entitlement.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';

class BillingRepository {
  BillingRepository({required Dio dio}) : _dio = dio;

  final Dio _dio;

  /// GET /billing/entitlements.
  Future<PlusEntitlement> fetchEntitlement() async {
    try {
      final response = await _dio.get(ApiEndpoints.billingEntitlements);
      return PlusEntitlement.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    } catch (e, st) {
      AppLogger.error('Entitlement parse failed', e, st);
      throw const ApiException(
        code: 'PARSE_ERROR',
        message: 'Something went wrong. Please try again.',
      );
    }
  }
}
