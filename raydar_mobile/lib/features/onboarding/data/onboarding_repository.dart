import 'package:dio/dio.dart';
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
          .map((e) => EmailProvider.fromJson(e as Map<String, dynamic>))
          .toList();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// POST /oauth/connect/:code → {"url": "https://..."}
  Future<String> getOAuthUrl(String providerCode) async {
    try {
      final response = await _dio.post(ApiEndpoints.oauthConnect(providerCode));
      final url = response.data['url'] as String?;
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

  /// GET /oauth/status → {"providers": ["google"]}
  Future<List<String>> checkConnectionStatus() async {
    try {
      final response = await _dio.get(ApiEndpoints.oauthStatus);
      final data = response.data as Map<String, dynamic>;
      final providers =
          (data['providers'] as List<dynamic>?)?.cast<String>() ?? [];
      return providers;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// POST /user/onboarding-complete
  Future<void> completeOnboarding() async {
    try {
      await _dio.post(ApiEndpoints.onboardingComplete);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }
}
