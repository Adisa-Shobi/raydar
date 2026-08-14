import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';

class JobRepository {
  /// First scan backfills the full window (the backend's 90-day max) so a new
  /// user's budget baseline can fill from existing inbox history instead of
  /// waiting ~2 months for forward data to accumulate. Later manual scans use
  /// the smaller default.
  static const int onboardingLookbackDays = 90;

  final DioClient _dioClient;

  JobRepository({required DioClient dioClient}) : _dioClient = dioClient;

  Future<String> startScan({
    int lookbackDays = 30,
    List<String>? senderIds,
  }) async {
    try {
      final response = await _dioClient.dio.post(
        ApiEndpoints.scan,
        data: {
          'lookback_days': lookbackDays,
          if (senderIds != null && senderIds.isNotEmpty)
            'sender_ids': senderIds,
        },
      );

      // Backend returns 202 Accepted with Location header for scans
      final location = response.headers.value('Location');
      if (location == null || location.isEmpty) {
        throw const ApiException(
          code: 'invalid_response',
          message: 'No Location header received from scan trigger',
        );
      }

      // Extract job id from location (e.g. /api/v1/job/<id>)
      final segments = Uri.parse(location).pathSegments;
      if (segments.isEmpty) {
        throw const ApiException(
          code: 'invalid_response',
          message: 'Invalid Location header format',
        );
      }

      return segments.last;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<JobStatus> getJobStatus(String jobId) async {
    try {
      final response = await _dioClient.dio.get(ApiEndpoints.jobStatus(jobId));
      return JobStatus.fromJson(response.data as Map<String, dynamic>);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }
}
