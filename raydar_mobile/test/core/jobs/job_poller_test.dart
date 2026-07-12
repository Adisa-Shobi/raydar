import 'dart:async';

import 'package:fake_async/fake_async.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/models/models.dart';

import '../../helpers/mocks.dart';

void main() {
  late MockJobRepository repository;

  setUp(() {
    repository = MockJobRepository();
  });

  JobStatus pendingStatus() => JobStatus(
    jobId: 'job-1',
    type: 'scan',
    userId: 'user-1',
    status: 'pending',
    progress: 0,
  );

  test('times out only after maxPollDuration has actually elapsed', () {
    fakeAsync((async) {
      when(
        () => repository.getJobStatus(any()),
      ).thenAnswer((_) async => pendingStatus());

      final poller = JobPoller(
        repository: repository,
        pollInterval: const Duration(seconds: 2),
        maxPollDuration: const Duration(seconds: 10),
      );

      Object? error;
      poller.statusStream.listen((_) {}, onError: (e) => error = e);

      poller.start('job-1');
      async.elapse(const Duration(seconds: 9));
      async.flushMicrotasks();

      expect(error, isNull);

      async.elapse(const Duration(seconds: 2));
      async.flushMicrotasks();

      expect(error, isA<TimeoutException>());

      poller.dispose();
    });
  });
}
