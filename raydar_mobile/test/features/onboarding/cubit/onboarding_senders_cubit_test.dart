import 'dart:async';

import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_state.dart';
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

  setUp(() {
    senderRepository = MockSenderRepository();
    jobRepository = MockJobRepository();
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
  });

  OnboardingSendersCubit buildCubit() => OnboardingSendersCubit(
    senderRepository: senderRepository,
    jobRepository: jobRepository,
    jobPoller: JobPoller(repository: jobRepository),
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
        metadata: {
          'candidates': candidates
              .map(
                (c) => {
                  'display_name': c.displayName,
                  'email': c.email,
                  'count': c.count,
                  'template_id': c.templateId,
                },
              )
              .toList(),
        },
      ),
    );
  }

  group('OnboardingSendersCubit', () {
    test('initial state has correct defaults', () {
      const state = OnboardingSendersState();
      expect(state.status, OnboardingSendersStatus.discovering);
      expect(state.discoveryProgress, 0);
      expect(state.candidates, isEmpty);
      expect(state.selectedEmails, isEmpty);
      expect(state.manualSenders, isEmpty);
    });

    group('discovery', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'pre-selects only template-covered candidates on completion',
        setUp: () => stubDiscoveryCompletes([_covered, _uncovered]),
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<OnboardingSendersState>()
              .having((s) => s.status, 'status', OnboardingSendersStatus.ready)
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

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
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
          isA<OnboardingSendersState>()
              .having((s) => s.status, 'status', OnboardingSendersStatus.ready)
              .having((s) => s.candidates, 'candidates', isEmpty),
        ],
      );

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'drops to ready even when start fails with something other than '
        'ApiException, so the screen never dead-ends on discovering',
        setUp: () {
          when(
            () => jobRepository.startSenderDiscovery(),
          ).thenAnswer((_) async => throw StateError('unexpected'));
        },
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<OnboardingSendersState>()
              .having((s) => s.status, 'status', OnboardingSendersStatus.ready)
              .having((s) => s.candidates, 'candidates', isEmpty),
        ],
      );

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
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
          isA<OnboardingSendersState>()
              .having((s) => s.status, 'status', OnboardingSendersStatus.ready)
              .having((s) => s.candidates, 'candidates', isEmpty),
        ],
      );

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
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
              // 'count' should be an int; this shape used to throw inside
              // the stream listener and leave the cubit stuck discovering.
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
          isA<OnboardingSendersState>()
              .having((s) => s.status, 'status', OnboardingSendersStatus.ready)
              .having((s) => s.candidates, 'candidates', isEmpty),
        ],
      );
    });

    group('selection', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'toggleCandidate adds then removes an email',
        build: buildCubit,
        act: (cubit) {
          cubit.toggleCandidate(_uncovered.email);
          cubit.toggleCandidate(_uncovered.email);
        },
        expect: () => [
          isA<OnboardingSendersState>().having(
            (s) => s.selectedEmails,
            'selectedEmails',
            {_uncovered.email},
          ),
          isA<OnboardingSendersState>().having(
            (s) => s.selectedEmails,
            'selectedEmails',
            isEmpty,
          ),
        ],
      );

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'addManualSender dedupes by email pattern',
        build: buildCubit,
        act: (cubit) {
          cubit.addManualSender('Standard Chartered', 'alerts@stanchart.com');
          cubit.addManualSender('Standard Chartered', 'alerts@stanchart.com');
        },
        expect: () => [
          isA<OnboardingSendersState>().having(
            (s) => s.manualSenders.length,
            'manualSenders.length',
            1,
          ),
        ],
      );

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'addManualSender dedupes case-insensitively',
        build: buildCubit,
        act: (cubit) {
          cubit.addManualSender('Standard Chartered', 'Alerts@StanChart.com');
          cubit.addManualSender('Standard Chartered', 'alerts@stanchart.com');
        },
        expect: () => [
          isA<OnboardingSendersState>().having(
            (s) => s.manualSenders.length,
            'manualSenders.length',
            1,
          ),
        ],
      );

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'addManualSender refuses an address already ticked as a candidate',
        build: buildCubit,
        seed: () => OnboardingSendersState(
          status: OnboardingSendersStatus.ready,
          candidates: const [_uncovered],
          selectedEmails: {_uncovered.email},
        ),
        act: (cubit) => cubit.addManualSender('M-Pesa (dup)', _uncovered.email),
        expect: () => [],
      );

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'removeManualSender removes by index',
        build: buildCubit,
        seed: () => const OnboardingSendersState(
          manualSenders: [
            CustomSenderEntry(
              providerName: 'Standard Chartered',
              emailPattern: 'alerts@stanchart.com',
            ),
          ],
        ),
        act: (cubit) => cubit.removeManualSender(0),
        expect: () => [
          isA<OnboardingSendersState>().having(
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
          expect(cubit.state.status, OnboardingSendersStatus.ready);

          cubit.toggleCandidate(_uncovered.email);
          cubit.addManualSender('Jumia', 'order@jumia.com');
          await cubit.proceed();

          expect(cubit.state.status, OnboardingSendersStatus.done);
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

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'dedupes at submit time when a manual entry coincides with a '
        'selected candidate (safety net behind the add-time guard)',
        build: buildCubit,
        seed: () => OnboardingSendersState(
          status: OnboardingSendersStatus.ready,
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

      test(
        'emits failure with the server message when submission fails',
        () async {
          when(
            () => senderRepository.bulkCreate(senders: any(named: 'senders')),
          ).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Server error'),
          );
          final cubit = buildCubit();
          addTearDown(cubit.close);

          cubit.addManualSender('Jumia', 'order@jumia.com');
          await cubit.proceed();

          expect(cubit.state.status, OnboardingSendersStatus.failure);
          expect(cubit.state.errorMessage, 'Server error');
        },
      );

      test('recovers with a generic failure (not stuck submitting) when '
          'submission throws something other than ApiException', () async {
        when(
          () => senderRepository.bulkCreate(senders: any(named: 'senders')),
        ).thenAnswer((_) async => throw StateError('unexpected'));
        final cubit = buildCubit();
        addTearDown(cubit.close);

        cubit.addManualSender('Jumia', 'order@jumia.com');
        await cubit.proceed();

        expect(cubit.state.status, OnboardingSendersStatus.failure);
        expect(cubit.state.errorMessage, isNotNull);
      });

      test('does not bulkCreate a manual entry already imported as a covered '
          'candidate (addManualSender only guards ticked candidates, not '
          'covered-but-unticked ones)', () async {
        stubDiscoveryCompletes([_covered, _uncovered]);
        final cubit = buildCubit();
        addTearDown(cubit.close);
        await Future<void>.delayed(const Duration(milliseconds: 100));

        // _covered starts ticked (template match); untick it, then add it
        // back manually under a different case. Also tick _uncovered so
        // bulkCreate has a real, non-duplicate entry to compare against.
        cubit.toggleCandidate(_covered.email);
        cubit.toggleCandidate(_uncovered.email);
        cubit.addManualSender('UBA (typed)', _covered.email.toUpperCase());
        cubit.toggleCandidate(_covered.email);
        await cubit.proceed();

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
            ],
          ),
        ).called(1);
      });

      test('errorMessage is cleared once a retry starts', () async {
        when(
          () => senderRepository.bulkCreate(senders: any(named: 'senders')),
        ).thenAnswer(
          (_) async =>
              throw const ApiException(code: '500', message: 'Server error'),
        );
        final cubit = buildCubit();
        addTearDown(cubit.close);

        cubit.addManualSender('Jumia', 'order@jumia.com');
        await cubit.proceed();
        expect(cubit.state.errorMessage, 'Server error');

        when(
          () => senderRepository.bulkCreate(senders: any(named: 'senders')),
        ).thenAnswer((_) async => []);
        unawaited(cubit.proceed());
        expect(cubit.state.status, OnboardingSendersStatus.submitting);
        expect(cubit.state.errorMessage, isNull);
      });
    });

    group('skip', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'moves straight to done',
        build: buildCubit,
        act: (cubit) => cubit.skip(),
        expect: () => [
          isA<OnboardingSendersState>().having(
            (s) => s.status,
            'status',
            OnboardingSendersStatus.done,
          ),
        ],
      );
    });

    group('OnboardingSendersState copyWith', () {
      test('preserves values when no arguments given', () {
        const state = OnboardingSendersState(
          status: OnboardingSendersStatus.ready,
          discoveryProgress: 50,
          candidates: [_covered],
          selectedEmails: {'uba.alert@ubagroup.com'},
        );
        final copy = state.copyWith();
        expect(copy.status, OnboardingSendersStatus.ready);
        expect(copy.discoveryProgress, 50);
        expect(copy.candidates, [_covered]);
        expect(copy.selectedEmails, {'uba.alert@ubagroup.com'});
      });

      test('totalSelected sums selected candidates and manual entries', () {
        const state = OnboardingSendersState(
          selectedEmails: {'a@x.com', 'b@x.com'},
          manualSenders: [
            CustomSenderEntry(providerName: 'X', emailPattern: 'x@y.com'),
          ],
        );
        expect(state.totalSelected, 3);
      });
    });
  });
}
