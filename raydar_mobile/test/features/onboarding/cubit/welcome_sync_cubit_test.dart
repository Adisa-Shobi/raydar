import 'package:bloc_test/bloc_test.dart';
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
  });
}
