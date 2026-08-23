import 'dart:async';

import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/senders/cubit/discover_senders_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/discover_senders_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

import '../../../helpers/mocks.dart';

const _covered = SenderCandidate(
  displayName: 'UBA',
  email: 'uba.alert@ubagroup.com',
  count: 31,
  templateId: 'tmpl-uba',
);
const _uncovered = SenderCandidate(
  displayName: 'M-Pesa',
  email: 'no-reply@safaricom.co.ke',
  count: 118,
);

void main() {
  late MockSenderRepository senderRepository;
  late MockJobRepository jobRepository;
  late MockDiscoveryCacheStore cacheStore;

  setUp(() {
    senderRepository = MockSenderRepository();
    jobRepository = MockJobRepository();
    cacheStore = MockDiscoveryCacheStore();
    // Default: discovery never resolves. Tests that care about its outcome
    // override this in their own setUp.
    when(
      () => jobRepository.startSenderDiscovery(),
    ).thenAnswer((_) => Completer<String>().future);
    when(
      () => senderRepository.importFromTemplates(
        templateIds: any(named: 'templateIds'),
        emailProvider: any(named: 'emailProvider'),
      ),
    ).thenAnswer((_) async => []);
    when(
      () => senderRepository.bulkCreate(senders: any(named: 'senders')),
    ).thenAnswer((_) async => []);
    when(() => senderRepository.fetchSenders()).thenAnswer((_) async => []);
    when(() => cacheStore.getCandidates()).thenReturn(const []);
    when(() => cacheStore.getDiscoveredAt()).thenReturn(null);
    when(() => cacheStore.getRetryAfterUntil()).thenReturn(null);
    when(() => cacheStore.saveCandidates(any())).thenAnswer((_) async {});
    when(() => cacheStore.saveRetryAfterUntil(any())).thenAnswer((_) async {});
  });

  DiscoverSendersCubit buildCubit({
    bool autoDiscover = true,
    bool triggerScanOnSuccess = false,
  }) => DiscoverSendersCubit(
    senderRepository: senderRepository,
    jobRepository: jobRepository,
    jobPoller: JobPoller(repository: jobRepository),
    cacheStore: cacheStore,
    autoDiscover: autoDiscover,
    triggerScanOnSuccess: triggerScanOnSuccess,
  );

  void stubDiscoveryCompletes(List<SenderCandidate> candidates) {
    when(
      () => jobRepository.startSenderDiscovery(),
    ).thenAnswer((_) async => 'job-123');
    when(() => jobRepository.getJobStatus('job-123')).thenAnswer(
      (_) async => JobStatus(
        jobId: 'job-123',
        type: 'onboarding:discover',
        userId: 'user',
        status: 'completed',
        progress: 100,
        metadata: {'candidates': candidates.map((c) => c.toJson()).toList()},
      ),
    );
  }

  group('DiscoverSendersCubit', () {
    test('DiscoverSendersState defaults to idle', () {
      const state = DiscoverSendersState();
      expect(state.status, DiscoverSendersStatus.idle);
      expect(state.discoveryProgress, 0);
      expect(state.candidates, isEmpty);
      expect(state.selectedEmails, isEmpty);
      expect(state.manualSenders, isEmpty);
      expect(state.retryAfterUntil, isNull);
    });

    test('autoDiscover: false issues no discovery on construction', () async {
      final cubit = buildCubit(autoDiscover: false);
      addTearDown(cubit.close);
      await Future<void>.delayed(const Duration(milliseconds: 50));
      expect(cubit.state.status, DiscoverSendersStatus.idle);
      verifyNever(() => jobRepository.startSenderDiscovery());
    });

    test('autoDiscover: false starts from cached candidates', () async {
      when(() => cacheStore.getCandidates()).thenReturn([_covered]);
      final discoveredAt = DateTime(2026, 1, 1);
      when(() => cacheStore.getDiscoveredAt()).thenReturn(discoveredAt);
      final cubit = buildCubit(autoDiscover: false);
      addTearDown(cubit.close);
      expect(cubit.state.candidates, [_covered]);
      expect(cubit.state.lastDiscoveredAt, discoveredAt);
    });

    group('discovery', () {
      blocTest<DiscoverSendersCubit, DiscoverSendersState>(
        'pre-selects only template-covered candidates on completion',
        setUp: () => stubDiscoveryCompletes([_covered, _uncovered]),
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<DiscoverSendersState>()
              .having((s) => s.status, 'status', DiscoverSendersStatus.ready)
              .having(
                (s) => s.candidates.map((c) => c.email),
                'candidate emails',
                [_covered.email, _uncovered.email],
              )
              .having((s) => s.selectedEmails, 'selectedEmails', {
                _covered.email,
              }),
        ],
      );

      blocTest<DiscoverSendersCubit, DiscoverSendersState>(
        'drops to ready with no candidates when discovery fails to start',
        setUp: () {
          when(() => jobRepository.startSenderDiscovery()).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Server error'),
          );
        },
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<DiscoverSendersState>()
              .having((s) => s.status, 'status', DiscoverSendersStatus.ready)
              .having((s) => s.candidates, 'candidates', isEmpty),
        ],
      );

      blocTest<DiscoverSendersCubit, DiscoverSendersState>(
        'drops to ready with no candidates when the job fails',
        setUp: () {
          when(
            () => jobRepository.startSenderDiscovery(),
          ).thenAnswer((_) async => 'job-123');
          when(() => jobRepository.getJobStatus('job-123')).thenAnswer(
            (_) async => JobStatus(
              jobId: 'job-123',
              type: 'onboarding:discover',
              userId: 'user',
              status: 'failed',
              progress: 0,
              error: 'boom',
            ),
          );
        },
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<DiscoverSendersState>()
              .having((s) => s.status, 'status', DiscoverSendersStatus.ready)
              .having((s) => s.candidates, 'candidates', isEmpty),
        ],
      );

      blocTest<DiscoverSendersCubit, DiscoverSendersState>(
        'drops to ready instead of hanging when candidate metadata is malformed',
        setUp: () {
          when(
            () => jobRepository.startSenderDiscovery(),
          ).thenAnswer((_) async => 'job-123');
          when(() => jobRepository.getJobStatus('job-123')).thenAnswer(
            (_) async => JobStatus(
              jobId: 'job-123',
              type: 'onboarding:discover',
              userId: 'user',
              status: 'completed',
              progress: 100,
              metadata: {
                'candidates': [
                  {'display_name': 'UBA', 'email': 'uba@ubagroup.com'},
                ],
              },
            ),
          );
        },
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<DiscoverSendersState>()
              .having((s) => s.status, 'status', DiscoverSendersStatus.ready)
              .having((s) => s.candidates, 'candidates', isEmpty),
        ],
      );

      test('filters out candidates already configured as senders', () async {
        when(() => senderRepository.fetchSenders()).thenAnswer(
          (_) async => [
            Sender(
              id: 's1',
              userId: 'user',
              providerName: _uncovered.displayName,
              emailProvider: 'gmail',
              emailPattern: _uncovered.email,
              isActive: true,
              createdAt: DateTime(2025, 1, 1),
              updatedAt: DateTime(2025, 1, 1),
            ),
          ],
        );
        stubDiscoveryCompletes([_covered, _uncovered]);
        final cubit = buildCubit();
        addTearDown(cubit.close);
        await Future<void>.delayed(const Duration(milliseconds: 100));

        expect(cubit.state.candidates.map((c) => c.email), [_covered.email]);
      });

      test(
        'a slow constructor-time filter never clobbers fresh discovery results',
        () async {
          const third = SenderCandidate(
            displayName: 'Equity',
            email: 'alerts@equitybank.co.ke',
            count: 12,
          );
          // Cache holds a stale candidate; discovery returns a different set.
          when(() => cacheStore.getCandidates()).thenReturn([_covered]);
          stubDiscoveryCompletes([_uncovered, third]);
          // Resolves only after discovery has already emitted.
          when(() => senderRepository.fetchSenders()).thenAnswer((_) async {
            await Future<void>.delayed(const Duration(milliseconds: 60));
            return [
              Sender(
                id: 's1',
                userId: 'user',
                providerName: third.displayName,
                emailProvider: 'gmail',
                emailPattern: third.email,
                isActive: true,
                createdAt: DateTime(2025, 1, 1),
                updatedAt: DateTime(2025, 1, 1),
              ),
            ];
          });

          final cubit = buildCubit();
          addTearDown(cubit.close);
          await Future<void>.delayed(const Duration(milliseconds: 200));

          // Fresh list minus the already-configured one, not the stale cache.
          expect(cubit.state.candidates.map((c) => c.email), [
            _uncovered.email,
          ]);
        },
      );

      test(
        'leaves cached candidates unfiltered when fetchSenders throws',
        () async {
          when(() => cacheStore.getCandidates()).thenReturn([_covered]);
          when(
            () => senderRepository.fetchSenders(),
          ).thenAnswer((_) async => throw StateError('network down'));
          final cubit = buildCubit(autoDiscover: false);
          addTearDown(cubit.close);
          await Future<void>.delayed(const Duration(milliseconds: 50));

          expect(cubit.state.candidates, [_covered]);
        },
      );

      test('drops to ready when discovery throws something other than '
          'ApiException', () async {
        when(
          () => jobRepository.startSenderDiscovery(),
        ).thenAnswer((_) async => throw StateError('unexpected'));
        final cubit = buildCubit(autoDiscover: false);
        addTearDown(cubit.close);

        await cubit.discover();

        expect(cubit.state.status, DiscoverSendersStatus.ready);
      });
    });

    group('rate limiting', () {
      test(
        'pre-flight guard: retryAfterUntil in the future makes no repository '
        'call and emits rateLimited',
        () async {
          when(
            () => cacheStore.getRetryAfterUntil(),
          ).thenReturn(DateTime.now().add(const Duration(minutes: 5)));
          final cubit = buildCubit(autoDiscover: false);
          addTearDown(cubit.close);

          await cubit.discover();

          expect(cubit.state.status, DiscoverSendersStatus.rateLimited);
          verifyNever(() => jobRepository.startSenderDiscovery());
        },
      );

      test('construction starts rateLimited when the cached deadline is still '
          'in the future', () async {
        when(
          () => cacheStore.getRetryAfterUntil(),
        ).thenReturn(DateTime.now().add(const Duration(minutes: 5)));
        final cubit = buildCubit(autoDiscover: false);
        addTearDown(cubit.close);

        expect(cubit.state.status, DiscoverSendersStatus.rateLimited);
        verifyNever(() => jobRepository.startSenderDiscovery());
      });

      test(
        '429 with Retry-After writes the deadline and emits rateLimited',
        () async {
          when(() => jobRepository.startSenderDiscovery()).thenAnswer(
            (_) async => throw const ApiException(
              code: 'RATE_LIMITED',
              message: 'rate limit exceeded',
              retryAfter: Duration(seconds: 600),
            ),
          );
          final cubit = buildCubit(autoDiscover: false);
          addTearDown(cubit.close);

          await cubit.discover();

          expect(cubit.state.status, DiscoverSendersStatus.rateLimited);
          expect(cubit.state.retryAfterUntil, isNotNull);
          final remaining = cubit.state.retryAfterUntil!.difference(
            DateTime.now(),
          );
          expect(remaining.inSeconds, greaterThan(590));
          verify(() => cacheStore.saveRetryAfterUntil(any())).called(1);
        },
      );

      test(
        '429 without Retry-After falls back to the default cooldown window',
        () async {
          when(() => jobRepository.startSenderDiscovery()).thenAnswer(
            (_) async => throw const ApiException(
              code: 'RATE_LIMITED',
              message: 'rate limit exceeded',
            ),
          );
          final cubit = buildCubit(autoDiscover: false);
          addTearDown(cubit.close);

          await cubit.discover();

          expect(cubit.state.status, DiscoverSendersStatus.rateLimited);
          final remaining = cubit.state.retryAfterUntil!.difference(
            DateTime.now(),
          );
          expect(remaining.inMinutes, greaterThanOrEqualTo(14));
        },
      );
    });

    group('job polling errors', () {
      test('a discovery-phase poll error recovers to ready', () async {
        when(
          () => jobRepository.startSenderDiscovery(),
        ).thenAnswer((_) async => 'job-123');
        final poller = JobPoller(
          repository: jobRepository,
          maxPollDuration: Duration.zero,
        );
        final cubit = DiscoverSendersCubit(
          senderRepository: senderRepository,
          jobRepository: jobRepository,
          jobPoller: poller,
          cacheStore: cacheStore,
        );
        addTearDown(cubit.close);

        await cubit.discover();
        await Future<void>.delayed(const Duration(milliseconds: 50));

        expect(cubit.state.status, DiscoverSendersStatus.ready);
      });

      test('a scan-phase poll error recovers to done', () async {
        when(
          () => senderRepository.bulkCreate(senders: any(named: 'senders')),
        ).thenAnswer(
          (_) async => [
            Sender(
              id: 'new-sender',
              userId: 'user',
              providerName: 'Jumia',
              emailProvider: 'gmail',
              emailPattern: 'order@jumia.com',
              isActive: true,
              createdAt: DateTime(2025, 1, 1),
              updatedAt: DateTime(2025, 1, 1),
            ),
          ],
        );
        when(
          () => jobRepository.startScan(
            lookbackDays: any(named: 'lookbackDays'),
            senderIds: any(named: 'senderIds'),
          ),
        ).thenAnswer((_) async => 'scan-job-1');
        final poller = JobPoller(
          repository: jobRepository,
          maxPollDuration: Duration.zero,
        );
        final cubit = DiscoverSendersCubit(
          senderRepository: senderRepository,
          jobRepository: jobRepository,
          jobPoller: poller,
          cacheStore: cacheStore,
          triggerScanOnSuccess: true,
        );
        addTearDown(cubit.close);

        cubit.addManualSender('Jumia', 'order@jumia.com');
        await cubit.proceed();
        await Future<void>.delayed(const Duration(milliseconds: 50));

        expect(cubit.state.status, DiscoverSendersStatus.done);
      });
    });

    group('selection', () {
      blocTest<DiscoverSendersCubit, DiscoverSendersState>(
        'toggleCandidate adds then removes an email',
        build: () => buildCubit(autoDiscover: false),
        act: (cubit) {
          cubit.toggleCandidate(_uncovered.email);
          cubit.toggleCandidate(_uncovered.email);
        },
        expect: () => [
          isA<DiscoverSendersState>().having(
            (s) => s.selectedEmails,
            'selectedEmails',
            {_uncovered.email},
          ),
          isA<DiscoverSendersState>().having(
            (s) => s.selectedEmails,
            'selectedEmails',
            isEmpty,
          ),
        ],
      );

      blocTest<DiscoverSendersCubit, DiscoverSendersState>(
        'addManualSender dedupes by email pattern',
        build: () => buildCubit(autoDiscover: false),
        act: (cubit) {
          cubit.addManualSender('Standard Chartered', 'alerts@stanchart.com');
          cubit.addManualSender('Standard Chartered', 'alerts@stanchart.com');
        },
        expect: () => [
          isA<DiscoverSendersState>().having(
            (s) => s.manualSenders.length,
            'manualSenders.length',
            1,
          ),
        ],
      );

      blocTest<DiscoverSendersCubit, DiscoverSendersState>(
        'addManualSender dedupes case-insensitively',
        build: () => buildCubit(autoDiscover: false),
        act: (cubit) {
          cubit.addManualSender('Standard Chartered', 'Alerts@StanChart.com');
          cubit.addManualSender('Standard Chartered', 'alerts@stanchart.com');
        },
        expect: () => [
          isA<DiscoverSendersState>().having(
            (s) => s.manualSenders.length,
            'manualSenders.length',
            1,
          ),
        ],
      );

      blocTest<DiscoverSendersCubit, DiscoverSendersState>(
        'addManualSender refuses an address already ticked as a candidate',
        build: () => buildCubit(autoDiscover: false),
        seed: () => DiscoverSendersState(
          status: DiscoverSendersStatus.ready,
          candidates: const [_uncovered],
          selectedEmails: {_uncovered.email},
        ),
        act: (cubit) => cubit.addManualSender('M-Pesa (dup)', _uncovered.email),
        expect: () => [],
      );

      test('addManualSender returns false on a duplicate, true otherwise', () {
        final cubit = buildCubit(autoDiscover: false);
        addTearDown(cubit.close);
        expect(
          cubit.addManualSender('Stanchart', 'alerts@stanchart.com'),
          isTrue,
        );
        expect(
          cubit.addManualSender('Stanchart', 'alerts@stanchart.com'),
          isFalse,
        );
      });

      blocTest<DiscoverSendersCubit, DiscoverSendersState>(
        'removeManualSender removes by index',
        build: () => buildCubit(autoDiscover: false),
        seed: () => const DiscoverSendersState(
          manualSenders: [
            CustomSenderEntry(
              providerName: 'Standard Chartered',
              emailPattern: 'alerts@stanchart.com',
            ),
          ],
        ),
        act: (cubit) => cubit.removeManualSender(0),
        expect: () => [
          isA<DiscoverSendersState>().having(
            (s) => s.manualSenders,
            'manualSenders',
            isEmpty,
          ),
        ],
      );
    });

    group('proceed', () {
      test(
        'imports covered picks and bulk-creates uncovered + manual entries',
        () async {
          stubDiscoveryCompletes([_covered, _uncovered]);
          final cubit = buildCubit();
          addTearDown(cubit.close);
          await Future<void>.delayed(const Duration(milliseconds: 100));
          expect(cubit.state.status, DiscoverSendersStatus.ready);

          cubit.toggleCandidate(_uncovered.email);
          cubit.addManualSender('Jumia', 'order@jumia.com');
          await cubit.proceed();

          expect(cubit.state.status, DiscoverSendersStatus.done);
          verify(
            () => senderRepository.importFromTemplates(
              templateIds: [_covered.templateId!],
              emailProvider: SenderRepository.defaultEmailProvider,
            ),
          ).called(1);
          verify(
            () => senderRepository.bulkCreate(
              senders: [
                (
                  providerName: _uncovered.displayName,
                  emailProvider: SenderRepository.defaultEmailProvider,
                  emailPattern: _uncovered.email,
                ),
                (
                  providerName: 'Jumia',
                  emailProvider: SenderRepository.defaultEmailProvider,
                  emailPattern: 'order@jumia.com',
                ),
              ],
            ),
          ).called(1);
        },
      );

      test(
        'emits failure with the server message when submission fails',
        () async {
          when(
            () => senderRepository.bulkCreate(senders: any(named: 'senders')),
          ).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Server error'),
          );
          final cubit = buildCubit(autoDiscover: false);
          addTearDown(cubit.close);

          cubit.addManualSender('Jumia', 'order@jumia.com');
          await cubit.proceed();

          expect(cubit.state.status, DiscoverSendersStatus.failure);
          expect(cubit.state.errorMessage, 'Server error');
        },
      );

      test('recovers with a generic failure when submission throws '
          'something other than ApiException', () async {
        when(
          () => senderRepository.bulkCreate(senders: any(named: 'senders')),
        ).thenAnswer((_) async => throw StateError('unexpected'));
        final cubit = buildCubit(autoDiscover: false);
        addTearDown(cubit.close);

        cubit.addManualSender('Jumia', 'order@jumia.com');
        await cubit.proceed();

        expect(cubit.state.status, DiscoverSendersStatus.failure);
        expect(cubit.state.errorMessage, isNotNull);
      });

      blocTest<DiscoverSendersCubit, DiscoverSendersState>(
        'dedupes at submit time when a manual entry coincides with a '
        'selected candidate (safety net behind the add-time guard)',
        build: () => buildCubit(autoDiscover: false),
        seed: () => DiscoverSendersState(
          status: DiscoverSendersStatus.ready,
          candidates: const [_uncovered],
          selectedEmails: {_uncovered.email},
          manualSenders: [
            CustomSenderEntry(
              providerName: 'Dup entry',
              emailPattern: _uncovered.email,
            ),
          ],
        ),
        act: (cubit) => cubit.proceed(),
        verify: (_) {
          verify(
            () => senderRepository.bulkCreate(
              senders: [
                (
                  providerName: _uncovered.displayName,
                  emailProvider: SenderRepository.defaultEmailProvider,
                  emailPattern: _uncovered.email,
                ),
              ],
            ),
          ).called(1);
        },
      );

      group('with triggerScanOnSuccess', () {
        setUp(() {
          when(
            () => senderRepository.bulkCreate(senders: any(named: 'senders')),
          ).thenAnswer(
            (_) async => [
              Sender(
                id: 'new-sender',
                userId: 'user',
                providerName: 'Jumia',
                emailProvider: 'gmail',
                emailPattern: 'order@jumia.com',
                isActive: true,
                createdAt: DateTime(2025, 1, 1),
                updatedAt: DateTime(2025, 1, 1),
              ),
            ],
          );
        });

        test('nothing added means no scan is started', () async {
          final cubit = buildCubit(
            autoDiscover: false,
            triggerScanOnSuccess: true,
          );
          addTearDown(cubit.close);

          await cubit.proceed();

          verifyNever(
            () => jobRepository.startScan(
              lookbackDays: any(named: 'lookbackDays'),
              senderIds: any(named: 'senderIds'),
            ),
          );
          expect(cubit.state.status, DiscoverSendersStatus.done);
        });

        test('starts a scan with the newly added sender ids', () async {
          when(
            () => jobRepository.startScan(
              lookbackDays: any(named: 'lookbackDays'),
              senderIds: any(named: 'senderIds'),
            ),
          ).thenAnswer((_) async => 'scan-job-1');
          when(() => jobRepository.getJobStatus('scan-job-1')).thenAnswer(
            (_) async => JobStatus(
              jobId: 'scan-job-1',
              type: 'scan',
              userId: 'user',
              status: 'completed',
              progress: 100,
            ),
          );
          final cubit = buildCubit(
            autoDiscover: false,
            triggerScanOnSuccess: true,
          );
          addTearDown(cubit.close);

          cubit.addManualSender('Jumia', 'order@jumia.com');
          await cubit.proceed();
          await Future<void>.delayed(const Duration(milliseconds: 100));

          verify(
            () => jobRepository.startScan(
              lookbackDays: any(named: 'lookbackDays'),
              senderIds: ['new-sender'],
            ),
          ).called(1);
          expect(cubit.state.status, DiscoverSendersStatus.done);
        });

        test('a scan status of failed still ends in done', () async {
          when(
            () => jobRepository.startScan(
              lookbackDays: any(named: 'lookbackDays'),
              senderIds: any(named: 'senderIds'),
            ),
          ).thenAnswer((_) async => 'scan-job-1');
          when(() => jobRepository.getJobStatus('scan-job-1')).thenAnswer(
            (_) async => JobStatus(
              jobId: 'scan-job-1',
              type: 'scan',
              userId: 'user',
              status: 'failed',
              progress: 0,
              error: 'boom',
            ),
          );
          final cubit = buildCubit(
            autoDiscover: false,
            triggerScanOnSuccess: true,
          );
          addTearDown(cubit.close);

          cubit.addManualSender('Jumia', 'order@jumia.com');
          await cubit.proceed();
          await Future<void>.delayed(const Duration(milliseconds: 100));

          expect(cubit.state.status, DiscoverSendersStatus.done);
        });

        test('a 409 (scan already running) still ends in done', () async {
          when(
            () => jobRepository.startScan(
              lookbackDays: any(named: 'lookbackDays'),
              senderIds: any(named: 'senderIds'),
            ),
          ).thenAnswer(
            (_) async => throw const ApiException(
              code: 'CONFLICT',
              message: 'scan already running',
            ),
          );
          final cubit = buildCubit(
            autoDiscover: false,
            triggerScanOnSuccess: true,
          );
          addTearDown(cubit.close);

          cubit.addManualSender('Jumia', 'order@jumia.com');
          await cubit.proceed();

          expect(cubit.state.status, DiscoverSendersStatus.done);
        });

        test('a 429 on the scan ends in scanFailed, not silent', () async {
          when(
            () => jobRepository.startScan(
              lookbackDays: any(named: 'lookbackDays'),
              senderIds: any(named: 'senderIds'),
            ),
          ).thenAnswer(
            (_) async => throw const ApiException(
              code: 'RATE_LIMITED',
              message: 'rate limit exceeded',
            ),
          );
          final cubit = buildCubit(
            autoDiscover: false,
            triggerScanOnSuccess: true,
          );
          addTearDown(cubit.close);

          cubit.addManualSender('Jumia', 'order@jumia.com');
          await cubit.proceed();

          expect(cubit.state.status, DiscoverSendersStatus.scanFailed);
          expect(cubit.state.errorMessage, isNotNull);
        });

        test(
          'a non-ApiException scan-start failure still ends in done',
          () async {
            when(
              () => jobRepository.startScan(
                lookbackDays: any(named: 'lookbackDays'),
                senderIds: any(named: 'senderIds'),
              ),
            ).thenAnswer((_) async => throw StateError('unexpected'));
            final cubit = buildCubit(
              autoDiscover: false,
              triggerScanOnSuccess: true,
            );
            addTearDown(cubit.close);

            cubit.addManualSender('Jumia', 'order@jumia.com');
            await cubit.proceed();

            expect(cubit.state.status, DiscoverSendersStatus.done);
          },
        );
      });
    });

    group('skip', () {
      blocTest<DiscoverSendersCubit, DiscoverSendersState>(
        'moves straight to done',
        build: () => buildCubit(autoDiscover: false),
        act: (cubit) => cubit.skip(),
        expect: () => [
          isA<DiscoverSendersState>().having(
            (s) => s.status,
            'status',
            DiscoverSendersStatus.done,
          ),
        ],
      );
    });

    group('DiscoverSendersState copyWith', () {
      test('preserves values when no arguments given', () {
        const state = DiscoverSendersState(
          status: DiscoverSendersStatus.ready,
          discoveryProgress: 50,
          candidates: [_covered],
          selectedEmails: {'uba.alert@ubagroup.com'},
        );
        final copy = state.copyWith();
        expect(copy.status, DiscoverSendersStatus.ready);
        expect(copy.discoveryProgress, 50);
        expect(copy.candidates, [_covered]);
        expect(copy.selectedEmails, {'uba.alert@ubagroup.com'});
      });

      test('totalSelected sums selected candidates and manual entries', () {
        const state = DiscoverSendersState(
          selectedEmails: {'a@x.com', 'b@x.com'},
          manualSenders: [
            CustomSenderEntry(providerName: 'X', emailPattern: 'x@y.com'),
          ],
        );
        expect(state.totalSelected, 3);
      });

      test('isCoolingDown flips false once retryAfterUntil lapses', () {
        final state = DiscoverSendersState(
          status: DiscoverSendersStatus.rateLimited,
          retryAfterUntil: DateTime.now().add(const Duration(minutes: 5)),
        );
        expect(state.isCoolingDown(DateTime.now()), isTrue);
        expect(
          state.isCoolingDown(DateTime.now().add(const Duration(minutes: 6))),
          isFalse,
        );
      });

      test('isCoolingDown is false with no retryAfterUntil', () {
        const state = DiscoverSendersState();
        expect(state.isCoolingDown(), isFalse);
      });
    });

    group('lastScannedLabel', () {
      test('null shows the never-scanned message', () {
        expect(lastScannedLabel(null), "You haven't scanned yet");
      });

      test('under a minute shows just now', () {
        final at = DateTime.now().subtract(const Duration(seconds: 30));
        expect(lastScannedLabel(at), 'Last scanned just now');
      });

      test('under an hour shows minutes', () {
        final at = DateTime.now().subtract(const Duration(minutes: 5));
        expect(lastScannedLabel(at), 'Last scanned 5 min ago');
      });

      test('under a day shows hours', () {
        final at = DateTime.now().subtract(const Duration(hours: 3));
        expect(lastScannedLabel(at), 'Last scanned 3h ago');
      });

      test('a day or more shows days', () {
        final at = DateTime.now().subtract(const Duration(days: 2));
        expect(lastScannedLabel(at), 'Last scanned 2d ago');
      });
    });

    group('minutesLeft', () {
      test('null returns 0', () {
        expect(minutesLeft(null), 0);
      });

      test('a past deadline clamps to 0', () {
        final until = DateTime.now().subtract(const Duration(minutes: 5));
        expect(minutesLeft(until), 0);
      });

      test('rounds a fractional minute up', () {
        final until = DateTime.now().add(const Duration(seconds: 90));
        expect(minutesLeft(until), 2);
      });

      test('an almost-whole minute stays at that minute', () {
        final until = DateTime.now().add(const Duration(minutes: 10));
        expect(minutesLeft(until), 10);
      });
    });
  });
}
