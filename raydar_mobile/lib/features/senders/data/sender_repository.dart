import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';

class SenderRepository {
  SenderRepository({required Dio dio}) : _dio = dio;

  static const defaultEmailProvider = 'gmail';

  final Dio _dio;

  /// GET /templates/regions → {"regions": [...]}
  Future<List<Region>> fetchRegions() async {
    try {
      final response = await _dio.get(ApiEndpoints.templateRegions);
      final data = response.data as Map<String, dynamic>;
      final list = (data['regions'] as List<dynamic>?) ?? [];
      return list
          .map((e) => Region.fromJson(e as Map<String, dynamic>))
          .toList();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// GET /templates → {"templates": [...], "pagination": {...}}
  Future<List<SenderTemplate>> fetchTemplates({String? region}) async {
    try {
      final queryParams = <String, dynamic>{};
      if (region != null) queryParams['region'] = region;

      final response = await _dio.get(
        ApiEndpoints.templates,
        queryParameters: queryParams,
      );
      final data = response.data as Map<String, dynamic>;
      final list = (data['templates'] as List<dynamic>?) ?? [];
      return list
          .map((e) => SenderTemplate.fromJson(e as Map<String, dynamic>))
          .toList();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// POST /senders → SenderResponse (201)
  Future<Sender> createSender({
    required String providerName,
    required String emailProvider,
    required String emailPattern,
  }) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.senders,
        data: {
          'provider_name': providerName,
          'email_provider': emailProvider,
          'email_pattern': emailPattern,
        },
      );
      return Sender.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// POST /senders/bulk → {"senders": [...]}
  Future<List<Sender>> bulkCreate({
    required List<
      ({String providerName, String emailProvider, String emailPattern})
    >
    senders,
  }) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.sendersBulk,
        data: {
          'senders': senders
              .map(
                (s) => {
                  'provider_name': s.providerName,
                  'email_provider': s.emailProvider,
                  'email_pattern': s.emailPattern,
                },
              )
              .toList(),
        },
      );
      final data = response.data as Map<String, dynamic>;
      final list = (data['senders'] as List<dynamic>?) ?? [];
      return list
          .map((e) => Sender.fromJson(e as Map<String, dynamic>))
          .toList();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// POST /senders/import → {"senders": [...]}
  Future<List<Sender>> importFromTemplates({
    required List<String> templateIds,
    required String emailProvider,
  }) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.sendersImport,
        data: {'template_ids': templateIds, 'email_provider': emailProvider},
      );
      final data = response.data as Map<String, dynamic>;
      final list = (data['senders'] as List<dynamic>?) ?? [];
      return list
          .map((e) => Sender.fromJson(e as Map<String, dynamic>))
          .toList();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// GET /senders → {"senders": [...], "pagination": {...}}
  Future<List<Sender>> fetchSenders() async {
    try {
      final response = await _dio.get(ApiEndpoints.senders);
      final data = response.data as Map<String, dynamic>;
      final list = (data['senders'] as List<dynamic>?) ?? [];
      return list
          .map((e) => Sender.fromJson(e as Map<String, dynamic>))
          .toList();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// PATCH /senders/:id → SenderResponse
  Future<Sender> updateSender(
    String id, {
    String? providerName,
    bool? isActive,
  }) async {
    try {
      final data = <String, dynamic>{};
      if (providerName != null) data['provider_name'] = providerName;
      if (isActive != null) data['is_active'] = isActive;

      final response = await _dio.patch(ApiEndpoints.sender(id), data: data);
      return Sender.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// DELETE /senders/:id → {"message": "..."}
  Future<void> deleteSender(String id) async {
    try {
      await _dio.delete(ApiEndpoints.sender(id));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }
}
