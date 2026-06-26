import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/network/network.dart';

class AccountDeleteResult {
  const AccountDeleteResult({required this.purgeAt, required this.message});

  final DateTime purgeAt;
  final String message;
}

class AccountRepository {
  AccountRepository({required Dio dio}) : _dio = dio;

  final Dio _dio;

  /// POST /user/deletion/request-code — sends a 6-digit OTP. Always 200.
  Future<void> requestDeletionCode() async {
    try {
      await _dio.post(ApiEndpoints.requestDeletionCode);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// DELETE /user — schedules the account for deletion.
  /// Pass [password] for password accounts, [code] for social-only accounts.
  Future<AccountDeleteResult> deleteAccount({
    String? password,
    String? code,
  }) async {
    try {
      final response = await _dio.delete(
        ApiEndpoints.deleteAccount,
        data: {'password': ?password, 'code': ?code},
        options: AuthInterceptor.skipRetry(),
      );
      final data = response.data as Map<String, dynamic>;
      return AccountDeleteResult(
        purgeAt: DateTime.parse(data['purge_at'] as String),
        message: data['message'] as String? ?? '',
      );
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }
}
