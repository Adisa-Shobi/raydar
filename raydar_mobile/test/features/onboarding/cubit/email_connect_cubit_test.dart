import 'dart:async';
import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/api_exceptions.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/onboarding/cubit/email_connect_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/email_connect_state.dart';

import '../../../helpers/mocks.dart';

const _gmailConnected = ConnectedProvider(
  provider: 'gmail',
  email: 'user@gmail.com',
);

const _outlookConnected = ConnectedProvider(
  provider: 'outlook',
  email: 'user@outlook.com',
);

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  late MockOnboardingRepository repository;
  late MockJobRepository jobRepository;
  late MockAppEventBus appEventBus;

  setUp(() {
    TestWidgetsFlutterBinding.ensureInitialized();
    repository = MockOnboardingRepository();
    jobRepository = MockJobRepository();
    appEventBus = MockAppEventBus();
  });

  void stubInitSuccess({List<ConnectedProvider> connected = const []}) {
    when(
      () => repository.fetchEmailProviders(),
    ).thenAnswer((_) async => testEmailProviders);
    when(
      () => repository.checkConnectionStatus(),
    ).thenAnswer((_) async => connected);
  }

  Future<void> waitForInit(EmailConnectCubit cubit) async {
    if (!cubit.state.isLoadingProviders) return;
    await cubit.stream.firstWhere((s) => !s.isLoadingProviders);
  }

  EmailConnectCubit buildCubit({JobPoller? jobPoller}) {
    when(() => jobRepository.startScan()).thenAnswer((_) async => 'job-123');
    when(() => jobRepository.getJobStatus('job-123')).thenAnswer(
      (_) async => JobStatus(
        jobId: 'job-123',
        type: 'scan',
        userId: 'user',
        status: 'completed',
        progress: 100,
      ),
    );
    return EmailConnectCubit(
      repository: repository,
      jobRepository: jobRepository,
      appEventBus: appEventBus,
      jobPoller: jobPoller ?? JobPoller(repository: jobRepository),
    );
  }

  group('EmailConnectCubit', () {
    test('initial state is correct', () {
      stubInitSuccess();
      final cubit = buildCubit();
      expect(cubit.state.status, EmailConnectStatus.initial);
      expect(cubit.state.isLoadingProviders, isTrue);
      expect(cubit.state.providers, isEmpty);
      expect(cubit.state.connectedProviders, isEmpty);
      expect(cubit.state.connectingProvider, isNull);
      expect(cubit.state.disconnectingProvider, isNull);
      addTearDown(cubit.close);
    });

    group('init', () {
      blocTest<EmailConnectCubit, EmailConnectState>(
        'loads providers and connected status on creation',
        setUp: () => stubInitSuccess(connected: [_gmailConnected]),
        build: buildCubit,
        wait: const Duration(milliseconds: 50),
        expect: () => [
          isA<EmailConnectState>()
              .having(
                (s) => s.isLoadingProviders,
                'isLoadingProviders',
                isFalse,
              )
              .having((s) => s.providers.length, 'providers.length', 3)
              .having(
                (s) => s.connectedProviders.map((c) => c.provider).toList(),
                'connectedProviders providers',
                ['gmail'],
              )
              .having(
                (s) => s.connectedProviders.map((c) => c.email).toList(),
                'connectedProviders emails',
                ['user@gmail.com'],
              ),
        ],
      );

      blocTest<EmailConnectCubit, EmailConnectState>(
        'handles init failure gracefully',
        setUp: () {
          when(() => repository.fetchEmailProviders()).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Server error'),
          );
          when(
            () => repository.checkConnectionStatus(),
          ).thenAnswer((_) async => []);
        },
        build: buildCubit,
        wait: const Duration(milliseconds: 50),
        expect: () => [
          isA<EmailConnectState>()
              .having(
                (s) => s.isLoadingProviders,
                'isLoadingProviders',
                isFalse,
              )
              .having((s) => s.providers, 'providers', isEmpty),
        ],
      );
    });

    group('disconnectProvider', () {
      blocTest<EmailConnectCubit, EmailConnectState>(
        'removes provider from connected list on success',
        setUp: () {
          stubInitSuccess(connected: [_gmailConnected]);
          when(
            () => repository.disconnectProvider(any()),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        act: (cubit) async {
          await waitForInit(cubit);
          unawaited(cubit.disconnectProvider('google'));
        },
        wait: const Duration(milliseconds: 50),
        skip: 1,
        expect: () => [
          isA<EmailConnectState>().having(
            (s) => s.disconnectingProvider,
            'disconnectingProvider',
            'google',
          ),
          isA<EmailConnectState>()
              .having(
                (s) => s.connectedProviders,
                'connectedProviders',
                isEmpty,
              )
              .having(
                (s) => s.disconnectingProvider,
                'disconnectingProvider',
                isNull,
              ),
        ],
        verify: (_) {
          verify(() => repository.disconnectProvider('gmail')).called(1);
        },
      );

      blocTest<EmailConnectCubit, EmailConnectState>(
        'uses code directly when no oauthProvider mapping exists',
        setUp: () {
          stubInitSuccess(connected: [_outlookConnected]);
          when(
            () => repository.disconnectProvider(any()),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        act: (cubit) async {
          await waitForInit(cubit);
          unawaited(cubit.disconnectProvider('outlook'));
        },
        wait: const Duration(milliseconds: 50),
        skip: 1,
        expect: () => [
          isA<EmailConnectState>().having(
            (s) => s.disconnectingProvider,
            'disconnectingProvider',
            'outlook',
          ),
          isA<EmailConnectState>()
              .having(
                (s) => s.connectedProviders,
                'connectedProviders',
                isEmpty,
              )
              .having(
                (s) => s.disconnectingProvider,
                'disconnectingProvider',
                isNull,
              ),
        ],
        verify: (_) {
          verify(() => repository.disconnectProvider('outlook')).called(1);
        },
      );

      blocTest<EmailConnectCubit, EmailConnectState>(
        'emits failure on API error',
        setUp: () {
          stubInitSuccess(connected: [_gmailConnected]);
          when(() => repository.disconnectProvider(any())).thenThrow(
            const ApiException(code: '404', message: 'No connection found'),
          );
        },
        build: buildCubit,
        act: (cubit) async {
          await waitForInit(cubit);
          unawaited(cubit.disconnectProvider('google'));
        },
        wait: const Duration(milliseconds: 50),
        skip: 1,
        expect: () => [
          isA<EmailConnectState>().having(
            (s) => s.disconnectingProvider,
            'disconnectingProvider',
            'google',
          ),
          isA<EmailConnectState>()
              .having((s) => s.status, 'status', EmailConnectStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'No connection found',
              )
              .having(
                (s) => s.disconnectingProvider,
                'disconnectingProvider',
                isNull,
              )
              .having(
                (s) => s.connectedProviders.map((c) => c.provider).toList(),
                'connectedProviders still has gmail',
                ['gmail'],
              ),
        ],
      );
    });

    group('scan progress', () {
      late MockJobPoller mockJobPoller;
      late StreamController<JobStatus> statusController;

      setUp(() {
        mockJobPoller = MockJobPoller();
        statusController = StreamController<JobStatus>.broadcast();
        when(
          () => mockJobPoller.statusStream,
        ).thenAnswer((_) => statusController.stream);
        when(() => mockJobPoller.start(any())).thenAnswer((_) {});
      });

      tearDown(() {
        statusController.close();
      });

      blocTest<EmailConnectCubit, EmailConnectState>(
        'updates progress and processed messages from poller',
        setUp: () => stubInitSuccess(),
        build: () => buildCubit(jobPoller: mockJobPoller),
        act: (cubit) async {
          await waitForInit(cubit);
          statusController.add(
            JobStatus(
              jobId: '123',
              type: 'scan',
              userId: 'user',
              status: 'running',
              progress: 50,
              metadata: {'processed': 42},
            ),
          );
        },
        wait: const Duration(milliseconds: 50),
        skip: 1,
        expect: () => [
          isA<EmailConnectState>()
              .having((s) => s.scanProgress, 'scanProgress', 50)
              .having(
                (s) => s.scanProcessedMessages,
                'scanProcessedMessages',
                42,
              ),
        ],
      );
    });

    group('proceed', () {
      blocTest<EmailConnectCubit, EmailConnectState>(
        'emits done status',
        setUp: () => stubInitSuccess(),
        build: buildCubit,
        act: (cubit) async {
          await waitForInit(cubit);
          cubit.proceed();
        },
        wait: const Duration(milliseconds: 50),
        skip: 1,
        expect: () => [
          isA<EmailConnectState>().having(
            (s) => s.status,
            'status',
            EmailConnectStatus.done,
          ),
        ],
      );
    });
  });
}
