import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockTemplateSubmissionRepository repository;
  late MockOnboardingRepository onboarding;

  setUp(() {
    repository = MockTemplateSubmissionRepository();
    onboarding = MockOnboardingRepository();
  });

  // Short timers keep poll-based tests fast and deterministic.
  SubmitBankCubit buildCubit({
    Duration pollInterval = const Duration(milliseconds: 20),
    Duration maxPollDuration = const Duration(milliseconds: 200),
  }) => SubmitBankCubit(
    repository: repository,
    onboardingRepository: onboarding,
    appEventBus: AppEventBus(),
    pollInterval: pollInterval,
    maxPollDuration: maxPollDuration,
  );

  // Valid form state, ready to create an intent.
  SubmitBankState validForm() => const SubmitBankState(
    status: SubmitBankStatus.optIn,
    bankName: 'Zenith Bank',
    transactionType: 'debit',
    forwardEmail: 'test@example.com',
  );

  group('SubmitBankCubit', () {
    test('initial state is checkingConnection', () {
      final cubit = buildCubit();
      expect(cubit.state.status, SubmitBankStatus.checkingConnection);
      expect(cubit.state.forwardEmail, isNull);
      expect(cubit.state.submission, isNull);
    });

    group('checkConnection', () {
      blocTest<SubmitBankCubit, SubmitBankState>(
        'emits optIn with the connected mailbox as forward email',
        setUp: () => when(
          () => onboarding.checkConnectionStatus(),
        ).thenAnswer((_) async => testConnectedProviders),
        build: buildCubit,
        act: (cubit) => cubit.checkConnection(),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.checkingConnection,
          ),
          isA<SubmitBankState>()
              .having((s) => s.status, 'status', SubmitBankStatus.optIn)
              .having(
                (s) => s.forwardEmail,
                'forwardEmail',
                'test@example.com',
              ),
        ],
      );

      test('initial transactionType is null (user must select)', () {
        final cubit = buildCubit();
        expect(cubit.state.transactionType, isNull);
        addTearDown(cubit.close);
      });

      blocTest<SubmitBankCubit, SubmitBankState>(
        'emits needsEmailConnection when no account is connected',
        setUp: () => when(
          () => onboarding.checkConnectionStatus(),
        ).thenAnswer((_) async => const []),
        build: buildCubit,
        act: (cubit) => cubit.checkConnection(),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.checkingConnection,
          ),
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.needsEmailConnection,
          ),
        ],
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'emits failure when the status check errors',
        setUp: () => when(
          () => onboarding.checkConnectionStatus(),
        ).thenThrow(const ApiException(code: 'x', message: 'boom')),
        build: buildCubit,
        act: (cubit) => cubit.checkConnection(),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.checkingConnection,
          ),
          isA<SubmitBankState>()
              .having((s) => s.status, 'status', SubmitBankStatus.failure)
              .having((s) => s.errorMessage, 'errorMessage', 'boom'),
        ],
      );
    });

    group('createIntent', () {
      blocTest<SubmitBankCubit, SubmitBankState>(
        'emits [creatingIntent, awaitingForward] on success',
        setUp: () => when(
          () => repository.createIntent(
            bankName: any(named: 'bankName'),
            transactionType: any(named: 'transactionType'),
          ),
        ).thenAnswer((_) async => buildSubmission()),
        build: buildCubit,
        seed: validForm,
        act: (cubit) => cubit.createIntent(),
        wait: const Duration(milliseconds: 10),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.creatingIntent,
          ),
          isA<SubmitBankState>()
              .having(
                (s) => s.status,
                'status',
                SubmitBankStatus.awaitingForward,
              )
              .having(
                (s) => s.submission?.token,
                'token',
                'RDR-AAAA-BBBB-CCCC',
              ),
        ],
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'on duplicate (409) stays on the form with the error message',
        setUp: () =>
            when(
              () => repository.createIntent(
                bankName: any(named: 'bankName'),
                transactionType: any(named: 'transactionType'),
              ),
            ).thenThrow(
              const ApiException(
                code: 'BANK_ALREADY_APPROVED',
                message: 'already submitted',
              ),
            ),
        build: buildCubit,
        seed: validForm,
        act: (cubit) => cubit.createIntent(),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.creatingIntent,
          ),
          isA<SubmitBankState>()
              .having((s) => s.status, 'status', SubmitBankStatus.create)
              .having((s) => s.errorCode, 'errorCode', 'BANK_ALREADY_APPROVED')
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'already submitted',
              )
              .having((s) => s.bankName, 'bankName', 'Zenith Bank'),
        ],
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'on rate limit (429) stays on the form with the error message',
        setUp: () =>
            when(
              () => repository.createIntent(
                bankName: any(named: 'bankName'),
                transactionType: any(named: 'transactionType'),
              ),
            ).thenThrow(
              const ApiException(code: 'RATE_LIMITED', message: 'slow down'),
            ),
        build: buildCubit,
        seed: validForm,
        act: (cubit) => cubit.createIntent(),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.creatingIntent,
          ),
          isA<SubmitBankState>()
              .having((s) => s.status, 'status', SubmitBankStatus.create)
              .having((s) => s.errorCode, 'errorCode', 'RATE_LIMITED'),
        ],
      );
    });

    group('createIntent does not poll', () {
      blocTest<SubmitBankCubit, SubmitBankState>(
        'stays on awaitingForward and never calls getSubmission',
        setUp: () => when(
          () => repository.createIntent(
            bankName: any(named: 'bankName'),
            transactionType: any(named: 'transactionType'),
          ),
        ).thenAnswer((_) async => buildSubmission()),
        build: buildCubit,
        seed: validForm,
        act: (cubit) => cubit.createIntent(),
        wait: const Duration(milliseconds: 60),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.creatingIntent,
          ),
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.awaitingForward,
          ),
        ],
        verify: (_) => verifyNever(() => repository.getSubmission(any())),
      );
    });

    group('startWaiting (polling)', () {
      SubmitBankState awaiting() => SubmitBankState(
        status: SubmitBankStatus.awaitingForward,
        submission: buildSubmission(),
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'transitions to reviewingPreview when the redacted email arrives',
        setUp: () => when(() => repository.getSubmission('sub-1')).thenAnswer(
          (_) async => buildSubmission(
            status: SubmissionStatus.redactedPreview,
            sampleEmails: [testRedactedEmail],
          ),
        ),
        build: buildCubit,
        seed: awaiting,
        act: (cubit) => cubit.startWaiting(),
        wait: const Duration(milliseconds: 60),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.waiting,
          ),
          isA<SubmitBankState>()
              .having(
                (s) => s.status,
                'status',
                SubmitBankStatus.reviewingPreview,
              )
              .having(
                (s) => s.submission?.sampleEmails,
                'emails',
                hasLength(1),
              ),
        ],
        verify: (_) =>
            verify(() => repository.getSubmission('sub-1')).called(1),
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'transitions to expired when the token expires while waiting',
        setUp: () => when(() => repository.getSubmission('sub-1')).thenAnswer(
          (_) async => buildSubmission(tokenExpiresAt: DateTime(2000)),
        ),
        build: buildCubit,
        seed: awaiting,
        act: (cubit) => cubit.startWaiting(),
        wait: const Duration(milliseconds: 60),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.waiting,
          ),
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.expired,
          ),
        ],
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'sets pollTimedOut after the polling cap with no forward',
        setUp: () => when(
          () => repository.getSubmission('sub-1'),
        ).thenAnswer((_) async => buildSubmission()),
        build: () => buildCubit(
          pollInterval: const Duration(milliseconds: 20),
          maxPollDuration: const Duration(milliseconds: 40),
        ),
        seed: awaiting,
        act: (cubit) => cubit.startWaiting(),
        wait: const Duration(milliseconds: 120),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.waiting,
          ),
          isA<SubmitBankState>().having(
            (s) => s.pollTimedOut,
            'pollTimedOut',
            isTrue,
          ),
        ],
      );
    });

    group('confirm', () {
      blocTest<SubmitBankCubit, SubmitBankState>(
        'emits [confirming, confirmed] on success',
        setUp: () => when(() => repository.confirm('sub-1')).thenAnswer(
          (_) async => buildSubmission(status: SubmissionStatus.pending),
        ),
        build: buildCubit,
        seed: () => SubmitBankState(
          status: SubmitBankStatus.reviewingPreview,
          submission: buildSubmission(status: SubmissionStatus.redactedPreview),
        ),
        act: (cubit) => cubit.confirm(),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.confirming,
          ),
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.confirmed,
          ),
        ],
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        're-syncs to current state on WRONG_STATE (409 race)',
        setUp: () {
          when(() => repository.confirm('sub-1')).thenThrow(
            const ApiException(code: 'WRONG_STATE', message: 'bad state'),
          );
          when(() => repository.getSubmission('sub-1')).thenAnswer(
            (_) async => buildSubmission(
              status: SubmissionStatus.redactedPreview,
              sampleEmails: [testRedactedEmail],
            ),
          );
        },
        build: buildCubit,
        seed: () => SubmitBankState(
          status: SubmitBankStatus.reviewingPreview,
          submission: buildSubmission(status: SubmissionStatus.redactedPreview),
        ),
        act: (cubit) => cubit.confirm(),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.confirming,
          ),
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.reviewingPreview,
          ),
        ],
        verify: (_) =>
            verify(() => repository.getSubmission('sub-1')).called(1),
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'WRONG_STATE where the server already advanced to pending lands on '
        'confirmed (never stuck on the confirming spinner)',
        setUp: () {
          when(() => repository.confirm('sub-1')).thenThrow(
            const ApiException(code: 'WRONG_STATE', message: 'bad state'),
          );
          when(() => repository.getSubmission('sub-1')).thenAnswer(
            (_) async => buildSubmission(status: SubmissionStatus.pending),
          );
        },
        build: buildCubit,
        seed: () => SubmitBankState(
          status: SubmitBankStatus.reviewingPreview,
          submission: buildSubmission(status: SubmissionStatus.redactedPreview),
        ),
        act: (cubit) => cubit.confirm(),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.confirming,
          ),
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.confirmed,
          ),
        ],
        verify: (_) =>
            verify(() => repository.getSubmission('sub-1')).called(1),
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'WRONG_STATE re-sync that itself fails falls back to reviewingPreview '
        '(never stuck on the confirming spinner)',
        setUp: () {
          when(() => repository.confirm('sub-1')).thenThrow(
            const ApiException(code: 'WRONG_STATE', message: 'bad state'),
          );
          when(
            () => repository.getSubmission('sub-1'),
          ).thenThrow(const ApiException(code: 'x', message: 'offline'));
        },
        build: buildCubit,
        seed: () => SubmitBankState(
          status: SubmitBankStatus.reviewingPreview,
          submission: buildSubmission(status: SubmissionStatus.redactedPreview),
        ),
        act: (cubit) => cubit.confirm(),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.confirming,
          ),
          isA<SubmitBankState>()
              .having(
                (s) => s.status,
                'status',
                SubmitBankStatus.reviewingPreview,
              )
              .having((s) => s.errorMessage, 'errorMessage', 'offline'),
        ],
      );
    });

    group('discard', () {
      blocTest<SubmitBankCubit, SubmitBankState>(
        'calls the repository to discard the in-flight submission',
        setUp: () =>
            when(() => repository.discard('sub-1')).thenAnswer((_) async {}),
        build: buildCubit,
        seed: () => SubmitBankState(
          status: SubmitBankStatus.awaitingForward,
          submission: buildSubmission(),
        ),
        act: (cubit) => cubit.discard(),
        verify: (_) => verify(() => repository.discard('sub-1')).called(1),
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'on API error stays on current step with errorMessage, does not emit failure',
        setUp: () => when(() => repository.discard('sub-1')).thenThrow(
          const ApiException(code: 'SERVER_ERROR', message: 'server error'),
        ),
        build: buildCubit,
        seed: () => SubmitBankState(
          status: SubmitBankStatus.waiting,
          submission: buildSubmission(),
        ),
        act: (cubit) => cubit.discard(),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.isDiscarding,
            'isDiscarding',
            true,
          ),
          isA<SubmitBankState>()
              .having((s) => s.status, 'status', SubmitBankStatus.waiting)
              .having((s) => s.isDiscarding, 'isDiscarding', false)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                contains('server error'),
              ),
        ],
      );
    });

    group('navigation', () {
      blocTest<SubmitBankCubit, SubmitBankState>(
        'proceedToCreate moves opt-in → create',
        build: buildCubit,
        seed: () => const SubmitBankState(status: SubmitBankStatus.optIn),
        act: (cubit) => cubit.proceedToCreate(),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.create,
          ),
        ],
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'backToOptIn moves create → opt-in, retaining the form',
        build: buildCubit,
        seed: () => const SubmitBankState(
          status: SubmitBankStatus.create,
          bankName: 'Zenith Bank',
          transactionType: 'debit',
        ),
        act: (cubit) => cubit.backToOptIn(),
        expect: () => [
          isA<SubmitBankState>()
              .having((s) => s.status, 'status', SubmitBankStatus.optIn)
              .having((s) => s.bankName, 'bankName', 'Zenith Bank'),
        ],
      );
    });

    group('startOver', () {
      blocTest<SubmitBankCubit, SubmitBankState>(
        'discards then returns to the create form keeping the forward email',
        setUp: () =>
            when(() => repository.discard('sub-1')).thenAnswer((_) async {}),
        build: buildCubit,
        seed: () => SubmitBankState(
          status: SubmitBankStatus.expired,
          submission: buildSubmission(),
          forwardEmail: 'test@example.com',
        ),
        act: (cubit) => cubit.startOver(),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.isDiscarding,
            'isDiscarding',
            false,
          ),
          isA<SubmitBankState>()
              .having((s) => s.status, 'status', SubmitBankStatus.create)
              .having(
                (s) => s.forwardEmail,
                'forwardEmail',
                'test@example.com',
              ),
        ],
        verify: (_) => verify(() => repository.discard('sub-1')).called(1),
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'stays on expired screen with error when discard fails',
        setUp: () => when(() => repository.discard('sub-1')).thenThrow(
          const ApiException(code: 'SERVER_ERROR', message: 'server error'),
        ),
        build: buildCubit,
        seed: () => SubmitBankState(
          status: SubmitBankStatus.expired,
          submission: buildSubmission(),
          forwardEmail: 'test@example.com',
        ),
        act: (cubit) => cubit.startOver(),
        expect: () => [
          isA<SubmitBankState>()
              .having((s) => s.status, 'status', SubmitBankStatus.expired)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Could not cancel submission: server error',
              ),
        ],
        verify: (_) => verify(() => repository.discard('sub-1')).called(1),
      );
    });

    group('resume', () {
      blocTest<SubmitBankCubit, SubmitBankState>(
        'opens a redacted_preview submission at the review step',
        build: buildCubit,
        act: (cubit) => cubit.resume(
          buildSubmission(
            status: SubmissionStatus.redactedPreview,
            sampleEmails: [testRedactedEmail],
          ),
        ),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.reviewingPreview,
          ),
        ],
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'opens an expired awaiting_forward submission at the expired step',
        build: buildCubit,
        act: (cubit) =>
            cubit.resume(buildSubmission(tokenExpiresAt: DateTime(2000))),
        expect: () => [
          isA<SubmitBankState>().having(
            (s) => s.status,
            'status',
            SubmitBankStatus.expired,
          ),
        ],
      );

      blocTest<SubmitBankCubit, SubmitBankState>(
        'opens an active awaiting_forward submission back on the forward step '
        '(code visible) and does not poll until the user forwards',
        setUp: () => when(
          () => onboarding.checkConnectionStatus(),
        ).thenAnswer((_) async => testConnectedProviders),
        build: buildCubit,
        act: (cubit) => cubit.resume(buildSubmission()),
        wait: const Duration(milliseconds: 30),
        expect: () => [
          isA<SubmitBankState>()
              .having(
                (s) => s.status,
                'status',
                SubmitBankStatus.awaitingForward,
              )
              .having(
                (s) => s.submission?.token,
                'token',
                'RDR-AAAA-BBBB-CCCC',
              ),
          // forwardEmail resolved from the connected mailbox
          isA<SubmitBankState>().having(
            (s) => s.forwardEmail,
            'forwardEmail',
            'test@example.com',
          ),
        ],
        verify: (_) => verifyNever(() => repository.getSubmission(any())),
      );
    });
  });
}
