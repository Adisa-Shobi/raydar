import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/jobs/poller.dart';
import 'package:raydar_mobile/core/models/models.dart';

/// Reusable polling loop for tracking the status of background jobs (e.g. scans).
/// It handles intervals, timeouts, and transient errors, emitting updates via a stream.
class JobPoller {
  JobPoller({
    required JobRepository repository,
    Duration pollInterval = const Duration(seconds: 2),
    Duration maxPollDuration = const Duration(minutes: 5),
  }) : _poller = Poller<JobStatus>(
         fetch: repository.getJobStatus,
         isTerminal: (status) =>
             status.status == 'completed' || status.status == 'failed',
         pollInterval: pollInterval,
         maxPollDuration: maxPollDuration,
       );

  final Poller<JobStatus> _poller;

  Stream<JobStatus> get statusStream => _poller.stream;

  void start(String jobId) => _poller.start(jobId);

  void stop() => _poller.stop();

  void dispose() => _poller.dispose();
}
