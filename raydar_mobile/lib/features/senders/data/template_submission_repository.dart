import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';

/// API client for the forward-token bank template submission flow.
/// Backend contract (all bearer-authed): `/api/v1/templates/submissions`.
class TemplateSubmissionRepository {
  TemplateSubmissionRepository({required Dio dio}) : _dio = dio;

  final Dio _dio;

  /// POST /templates/submissions/intents → 201 submission.
  /// Throws ApiException with code `RATE_LIMITED` (429) which the caller maps
  /// to friendly copy.
  Future<TemplateSubmission> createIntent({
    required String bankName,
    required String transactionType,
  }) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.submissionIntents,
        data: {'bank_name': bankName, 'transaction_type': transactionType},
      );
      return TemplateSubmission.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// GET /templates/submissions/mine → {"submissions": [...]} (newest-first).
  Future<List<TemplateSubmission>> listMine() async {
    try {
      final response = await _dio.get(ApiEndpoints.submissionsMine);
      final data = response.data as Map<String, dynamic>;
      final list = (data['submissions'] as List<dynamic>?) ?? [];
      return list
          .map((e) => TemplateSubmission.fromJson(e as Map<String, dynamic>))
          .toList();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// GET /templates/submissions/coverage → {"banks": [...]} — banks with
  /// transaction types already taken by a live template or in-review
  /// submission. Drives create-step suggestions + chip gating.
  Future<List<BankCoverage>> fetchCoverage() async {
    try {
      final response = await _dio.get(ApiEndpoints.submissionsCoverage);
      final data = response.data as Map<String, dynamic>;
      final list = (data['banks'] as List<dynamic>?) ?? [];
      return list
          .map((e) => BankCoverage.fromJson(e as Map<String, dynamic>))
          .toList();
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// GET /templates/submissions/:id → full submission incl. redacted emails.
  Future<TemplateSubmission> getSubmission(String id) async {
    try {
      final response = await _dio.get(ApiEndpoints.submission(id));
      return TemplateSubmission.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// POST /templates/submissions/:id/confirm → flips redacted_preview→pending.
  /// Throws ApiException code `WRONG_STATE` (409) if not in redacted_preview.
  Future<TemplateSubmission> confirm(String id) async {
    try {
      final response = await _dio.post(ApiEndpoints.submissionConfirm(id));
      return TemplateSubmission.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  /// DELETE /templates/submissions/:id → discards an in-flight submission.
  Future<void> discard(String id) async {
    try {
      await _dio.delete(ApiEndpoints.submission(id));
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }
}
