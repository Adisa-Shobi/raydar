import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/models/connected_provider.dart';
import 'package:raydar_mobile/core/models/email_provider.dart';
import 'package:raydar_mobile/core/network/network.dart';

class OnboardingRepository {
  OnboardingRepository({required Dio dio}) : _dio = dio;

  final Dio _dio;

  /// GET /oauth/email-providers → {"providers": [...]}
  Future<List<EmailProvider>> fetchEmailProviders() async {
    try {
      final response = await _dio.get(ApiEndpoints.oauthEmailProviders);
      final data = response.data as Map<String, dynamic>;
      final list = (data['providers'] as List<dynamic>?) ?? [];
      return list
          .whereType<Map<String, dynamic>>()
          .map(EmailProvider.fromJson)
          .toList();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// POST /oauth/connect/:code → {"url": "https://..."}
  Future<String> getOAuthUrl(String providerCode) async {
    try {
      final response = await _dio.post(ApiEndpoints.oauthConnect(providerCode));
      final data = response.data as Map<String, dynamic>;
      final url = data['url'] as String?;
      if (url == null) {
        throw const ApiException(
          code: 'missing_url',
          message: 'Could not get authorization URL. Please try again.',
        );
      }
      return url;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// POST /oauth/disconnect/:code
  Future<void> disconnectProvider(String providerCode) async {
    try {
      await _dio.post(ApiEndpoints.oauthDisconnect(providerCode));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// GET /oauth/status → {"providers": [{"provider": "google", "email": "..."}]}
  Future<List<ConnectedProvider>> checkConnectionStatus() async {
    try {
      final response = await _dio.get(ApiEndpoints.oauthStatus);
      final data = response.data as Map<String, dynamic>;
      final list = (data['providers'] as List<dynamic>?) ?? [];
      return list
          .whereType<Map<String, dynamic>>()
          .where((m) => m['provider'] is String && m['email'] is String)
          .map(ConnectedProvider.fromJson)
          .toList();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// POST /onboarding/scan → {"processed": N, "message": "..."}
  /// Returns processed count + whether scan is running asynchronously (202).
  Future<({int processed, bool isAsync})> scanInbox({
    int lookbackDays = 30,
  }) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.onboardingScan,
        data: {'lookback_days': lookbackDays},
      );
      final data = response.data as Map<String, dynamic>;
      final processed = (data['processed'] as num?)?.toInt() ?? 0;
      return (processed: processed, isAsync: response.statusCode == 202);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }
}
