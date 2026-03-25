import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';

class SettingsRepository {
  SettingsRepository({required Dio dio}) : _dio = dio;

  final Dio _dio;

  /// GET /user/settings
  Future<UserSettings> fetchSettings() async {
    try {
      final response = await _dio.get(ApiEndpoints.userSettings);
      return UserSettings.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    } catch (e) {
      throw const ApiException(
        code: 'PARSE_ERROR',
        message: 'Something went wrong. Please try again.',
      );
    }
  }

  /// PATCH /user/settings — sends only the provided fields.
  Future<UserSettings> updateSettings(Map<String, dynamic> patch) async {
    try {
      final response = await _dio.patch(ApiEndpoints.userSettings, data: patch);
      return UserSettings.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    } catch (e) {
      throw const ApiException(
        code: 'PARSE_ERROR',
        message: 'Something went wrong. Please try again.',
      );
    }
  }

  /// GET /currencies
  Future<List<Currency>> fetchCurrencies() async {
    try {
      final response = await _dio.get(ApiEndpoints.currencies);
      final data = response.data as Map<String, dynamic>;
      final list = (data['currencies'] as List<dynamic>?) ?? [];
      return list
          .map((e) => Currency.fromJson(e as Map<String, dynamic>))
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
}
