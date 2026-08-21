import 'package:bloc_test/bloc_test.dart';
import 'package:fake_async/fake_async.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/features/onboarding/cubit/welcome_sync_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/welcome_sync_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockJobRepository jobRepository;
  late MockAuthCubit authCubit;

  setUp(() {
    jobRepository = MockJobRepository();
    authCubit = MockAuthCubit();
  });

  WelcomeSyncCubit buildCubit() {
    when(
      () => jobRepository.startScan(lookbackDays: any(named: 'lookbackDays')),
    ).thenAnswer((_) async => 'job-123');
    when(() => jobRepository.getJobStatus('job-123')).thenAnswer(
      (_) async => JobStatus(
        jobId: 'job-123',
        type: 'scan',
        userId: 'user',
        status: 'completed',
        progress: 100,
        metadata: {'processed': 3},
      ),
    );
    when(() => authCubit.markOnboardingComplete()).thenAnswer((_) async {});
    return WelcomeSyncCubit(
      jobRepository: jobRepository,
      authCubit: authCubit,
      jobPoller: JobPoller(repository: jobRepository),
    );
  }

  group('WelcomeSyncCubit', () {
    test('initial state has correct defaults', () {
      const state = WelcomeSyncState();
      expect(state.status, WelcomeSyncStatus.initial);
      expect(state.currentTipIndex, 0);
      expect(state.onboardingMarked, isFalse);
      expect(state.processedCount, isNull);
    });

    group('_init', () {
      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'emits scanDone on success without auto-marking onboarding',
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<WelcomeSyncState>()
              .having((s) => s.status, 'status', WelcomeSyncStatus.scanDone)
              .having((s) => s.processedCount, 'processedCount', 3)
              .having((s) => s.onboardingMarked, 'onboardingMarked', isFalse),
        ],
        verify: (_) {
          verifyNever(() => authCubit.markOnboardingComplete());
        },
      );

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'emits scanFailed with error message on scan failure',
        setUp: () {
          when(
            () => jobRepository.startScan(
              lookbackDays: any(named: 'lookbackDays'),
            ),
          ).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Server error'),
          );
        },
        build: () => WelcomeSyncCubit(
          jobRepository: jobRepository,
          authCubit: authCubit,
          jobPoller: JobPoller(repository: jobRepository),
        ),
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<WelcomeSyncState>()
              .having((s) => s.status, 'status', WelcomeSyncStatus.scanFailed)
              .having((s) => s.errorMessage, 'errorMessage', 'Server error')
              .having((s) => s.onboardingMarked, 'onboardingMarked', isFalse),
        ],
        verify: (_) {
          verifyNever(() => authCubit.markOnboardingComplete());
        },
      );

      test('emits backgrounding after backgroundAfter elapses while still '
          'running, then scanDone once the job completes', () {
        fakeAsync((async) {
          when(
            () => jobRepository.startScan(
              lookbackDays: any(named: 'lookbackDays'),
            ),
          ).thenAnswer((_) async => 'job-123');
          var call = 0;
          when(() => jobRepository.getJobStatus('job-123')).thenAnswer((
            _,
          ) async {
            call++;
            return JobStatus(
              jobId: 'job-123',
              type: 'scan',
              userId: 'user',
              status: call == 1 ? 'running' : 'completed',
              progress: call == 1 ? 10 : 100,
              metadata: {'processed': call == 1 ? 0 : 3},
            );
          });

          final cubit = WelcomeSyncCubit(
            jobRepository: jobRepository,
            authCubit: authCubit,
            jobPoller: JobPoller(
              repository: jobRepository,
              // Longer than backgroundAfter so the periodic poll's second
              // tick (returning "completed") can't land before the
              // background timer fires.
              pollInterval: const Duration(seconds: 10),
            ),
            backgroundAfter: const Duration(seconds: 5),
          );
          final statuses = <WelcomeSyncStatus>[];
          cubit.stream.listen((s) => statuses.add(s.status));

          async
              .flushMicrotasks(); // startScan resolves + immediate poll (running)
          expect(statuses, [WelcomeSyncStatus.scanning]);

          async.elapse(const Duration(seconds: 5)); // backgroundAfter fires
          async.flushMicrotasks();
          expect(statuses.last, WelcomeSyncStatus.backgrounding);

          async.elapse(const Duration(seconds: 5)); // next poll tick: completed
          async.flushMicrotasks();
          expect(statuses.last, WelcomeSyncStatus.scanDone);
          expect(cubit.state.processedCount, 3);

          cubit.close();
        });
      });

      test('never emits backgrounding when the scan completes before '
          'backgroundAfter', () {
        fakeAsync((async) {
          when(
            () => jobRepository.startScan(
              lookbackDays: any(named: 'lookbackDays'),
            ),
          ).thenAnswer((_) async => 'job-123');
          when(() => jobRepository.getJobStatus('job-123')).thenAnswer(
            (_) async => JobStatus(
              jobId: 'job-123',
              type: 'scan',
              userId: 'user',
              status: 'completed',
              progress: 100,
              metadata: {'processed': 3},
            ),
          );

          final cubit = WelcomeSyncCubit(
            jobRepository: jobRepository,
            authCubit: authCubit,
            jobPoller: JobPoller(repository: jobRepository),
            backgroundAfter: const Duration(seconds: 5),
          );
          final statuses = <WelcomeSyncStatus>[];
          cubit.stream.listen((s) => statuses.add(s.status));

          async
              .flushMicrotasks(); // startScan resolves + immediate poll (completed)
          expect(statuses, [WelcomeSyncStatus.scanDone]);

          async.elapse(const Duration(seconds: 10)); // past backgroundAfter
          async.flushMicrotasks();
          expect(statuses, [WelcomeSyncStatus.scanDone]); // unchanged

          cubit.close();
        });
      });

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'emits scanFailed when startScan throws something other than '
        'ApiException, and the button stays enabled',
        setUp: () {
          when(
            () => jobRepository.startScan(
              lookbackDays: any(named: 'lookbackDays'),
            ),
          ).thenAnswer((_) async => throw Exception('socket closed'));
        },
        build: () => WelcomeSyncCubit(
          jobRepository: jobRepository,
          authCubit: authCubit,
          jobPoller: JobPoller(repository: jobRepository),
        ),
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<WelcomeSyncState>()
              .having((s) => s.status, 'status', WelcomeSyncStatus.scanFailed)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Could not start scan',
              ),
        ],
        verify: (cubit) {
          expect(cubit.state.canLeave, isTrue);
        },
      );
    });

    group('completeOnboarding', () {
      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'flips onboardingMarked and calls authCubit.markOnboardingComplete',
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        skip: 1,
        act: (cubit) => cubit.completeOnboarding(),
        expect: () => [
          isA<WelcomeSyncState>().having(
            (s) => s.onboardingMarked,
            'onboardingMarked',
            isTrue,
          ),
        ],
        verify: (_) {
          verify(() => authCubit.markOnboardingComplete()).called(1);
        },
      );

      blocTest<WelcomeSyncCubit, WelcomeSyncState>(
        'leaves onboardingMarked false when markOnboardingComplete throws',
        setUp: () {
          when(
            () => jobRepository.startScan(
              lookbackDays: any(named: 'lookbackDays'),
            ),
          ).thenAnswer((_) async => 'job-123');
          when(() => jobRepository.getJobStatus('job-123')).thenAnswer(
            (_) async => JobStatus(
              jobId: 'job-123',
              type: 'scan',
              userId: 'user',
              status: 'completed',
              progress: 100,
              metadata: {'processed': 0},
            ),
          );
          when(
            () => authCubit.markOnboardingComplete(),
          ).thenThrow(Exception('Local storage error'));
        },
        build: () => WelcomeSyncCubit(
          jobRepository: jobRepository,
          authCubit: authCubit,
          jobPoller: JobPoller(repository: jobRepository),
        ),
        wait: const Duration(milliseconds: 100),
        skip: 1,
        act: (cubit) => cubit.completeOnboarding(),
        expect: () => [],
        verify: (cubit) {
          expect(cubit.state.onboardingMarked, isFalse);
        },
      );
    });

    group('WelcomeSyncState copyWith', () {
      test('preserves values when no arguments given', () {
        const state = WelcomeSyncState(
          status: WelcomeSyncStatus.scanDone,
          currentTipIndex: 2,
          onboardingMarked: true,
          processedCount: 5,
        );
        final copy = state.copyWith();
        expect(copy.status, WelcomeSyncStatus.scanDone);
        expect(copy.currentTipIndex, 2);
        expect(copy.onboardingMarked, isTrue);
        expect(copy.processedCount, 5);
      });

      test('overrides specified values', () {
        const state = WelcomeSyncState();
        final copy = state.copyWith(
          status: WelcomeSyncStatus.scanDone,
          currentTipIndex: 3,
          onboardingMarked: true,
          processedCount: 10,
        );
        expect(copy.status, WelcomeSyncStatus.scanDone);
        expect(copy.currentTipIndex, 3);
        expect(copy.onboardingMarked, isTrue);
        expect(copy.processedCount, 10);
      });
    });

    group('WelcomeSyncState derived getters', () {
      test('isScanInFlight is true only while scanning or backgrounding', () {
        for (final status in WelcomeSyncStatus.values) {
          final inFlight =
              status == WelcomeSyncStatus.scanning ||
              status == WelcomeSyncStatus.backgrounding;
          expect(
            WelcomeSyncState(status: status).isScanInFlight,
            inFlight,
            reason: status.toString(),
          );
        }
      });

      test('canLeave is false only for initial and scanning', () {
        for (final status in WelcomeSyncStatus.values) {
          final canLeave =
              status != WelcomeSyncStatus.initial &&
              status != WelcomeSyncStatus.scanning;
          expect(
            WelcomeSyncState(status: status).canLeave,
            canLeave,
            reason: status.toString(),
          );
        }
      });
    });
  });
}
