import 'dart:async';

import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';

/// Reusable polling loop for tracking the status of background jobs (e.g. scans).
/// It handles intervals, timeouts, and transient errors, emitting updates via a stream.
class JobPoller {
  final JobRepository _repository;
  final Duration pollInterval;
  final Duration maxPollDuration;

  Timer? _pollTimer;
  Duration _elapsed = Duration.zero;
  String? _jobId;

  final _statusController = StreamController<JobStatus>.broadcast();

  JobPoller({
    required JobRepository repository,
    this.pollInterval = const Duration(seconds: 2),
    this.maxPollDuration = const Duration(minutes: 5),
  }) : _repository = repository;

  Stream<JobStatus> get statusStream => _statusController.stream;

  void start(String jobId) {
    stop();
    _jobId = jobId;
    _elapsed = Duration.zero;
    _pollTimer = Timer.periodic(pollInterval, (_) => _poll());
    // Trigger an immediate poll
    _poll();
  }

  void stop() {
    _pollTimer?.cancel();
    _pollTimer = null;
    _jobId = null;
  }

  Future<void> _poll() async {
    final jobId = _jobId;
    if (jobId == null) {
      stop();
      return;
    }

    _elapsed += pollInterval;
    if (_elapsed >= maxPollDuration) {
      stop();
      _statusController.addError(
        TimeoutException('Job polling timed out after $maxPollDuration'),
      );
      return;
    }

    try {
      final status = await _repository.getJobStatus(jobId);

      // start() may have moved on to a new jobId while this await was in
      // flight; a stale result must not reach the stream or stop the poll
      // for the job that's now active.
      if (_jobId != jobId || _statusController.isClosed) return;

      _statusController.add(status);

      if (status.status == 'completed' || status.status == 'failed') {
        stop();
      }
    } on ApiException catch (e) {
      AppLogger.warning('Job poll failed for $jobId: ${e.message}');
      // Transient error, keep polling
    } catch (e, st) {
      AppLogger.error('Unexpected error polling job $jobId', e, st);
      // Let it keep polling in case it recovers, unless it's a fatal error
    }
  }

  void dispose() {
    stop();
    _statusController.close();
  }
}
