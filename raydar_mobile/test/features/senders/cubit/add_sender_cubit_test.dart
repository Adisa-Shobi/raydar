import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/senders/cubit/add_sender_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/add_sender_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockSenderRepository repository;

  setUp(() {
    repository = MockSenderRepository();
  });

  AddSenderCubit buildCubit() => AddSenderCubit(repository: repository);

  group('AddSenderCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, AddSenderStatus.initial);
      expect(cubit.state.providerName, '');
      expect(cubit.state.emailPattern, '');
      expect(cubit.state.isFormValid, isFalse);
      expect(cubit.state.errorMessage, isNull);
    });

    group('updateProviderName', () {
      blocTest<AddSenderCubit, AddSenderState>(
        'updates providerName',
        build: buildCubit,
        act: (cubit) => cubit.updateProviderName('Chase Bank'),
        expect: () => [
          isA<AddSenderState>().having(
            (s) => s.providerName,
            'providerName',
            'Chase Bank',
          ),
        ],
      );
    });

    group('updateEmailPattern', () {
      blocTest<AddSenderCubit, AddSenderState>(
        'updates emailPattern',
        build: buildCubit,
        act: (cubit) => cubit.updateEmailPattern('alerts@chase.com'),
        expect: () => [
          isA<AddSenderState>().having(
            (s) => s.emailPattern,
            'emailPattern',
            'alerts@chase.com',
          ),
        ],
      );
    });

    group('isFormValid', () {
      test('returns false when providerName is empty', () {
        const state = AddSenderState(emailPattern: 'alerts@chase.com');
        expect(state.isFormValid, isFalse);
      });

      test('returns false when emailPattern is empty', () {
        const state = AddSenderState(providerName: 'Chase Bank');
        expect(state.isFormValid, isFalse);
      });

      test('returns false when both are whitespace only', () {
        const state = AddSenderState(providerName: '   ', emailPattern: '  ');
        expect(state.isFormValid, isFalse);
      });

      test('returns true when both fields are non-empty', () {
        const state = AddSenderState(
          providerName: 'Chase Bank',
          emailPattern: 'alerts@chase.com',
        );
        expect(state.isFormValid, isTrue);
      });
    });

    group('submit', () {
      blocTest<AddSenderCubit, AddSenderState>(
        'does nothing when form is invalid',
        build: buildCubit,
        act: (cubit) => cubit.submit(),
        expect: () => [],
        verify: (_) {
          verifyNever(
            () => repository.createSender(
              providerName: any(named: 'providerName'),
              emailProvider: any(named: 'emailProvider'),
              emailPattern: any(named: 'emailPattern'),
            ),
          );
        },
      );

      blocTest<AddSenderCubit, AddSenderState>(
        'emits [submitting, success] on successful creation',
        setUp: () {
          when(
            () => repository.createSender(
              providerName: any(named: 'providerName'),
              emailProvider: any(named: 'emailProvider'),
              emailPattern: any(named: 'emailPattern'),
            ),
          ).thenAnswer((_) async => testSender);
        },
        build: buildCubit,
        seed: () => const AddSenderState(
          providerName: 'Chase Bank',
          emailPattern: 'alerts@chase.com',
        ),
        act: (cubit) => cubit.submit(),
        expect: () => [
          isA<AddSenderState>().having(
            (s) => s.status,
            'status',
            AddSenderStatus.submitting,
          ),
          isA<AddSenderState>().having(
            (s) => s.status,
            'status',
            AddSenderStatus.success,
          ),
        ],
      );

      blocTest<AddSenderCubit, AddSenderState>(
        'emits [submitting, failure] on API error',
        setUp: () {
          when(
            () => repository.createSender(
              providerName: any(named: 'providerName'),
              emailProvider: any(named: 'emailProvider'),
              emailPattern: any(named: 'emailPattern'),
            ),
          ).thenThrow(
            const ApiException(code: '400', message: 'Invalid sender'),
          );
        },
        build: buildCubit,
        seed: () => const AddSenderState(
          providerName: 'Chase Bank',
          emailPattern: 'alerts@chase.com',
        ),
        act: (cubit) => cubit.submit(),
        expect: () => [
          isA<AddSenderState>().having(
            (s) => s.status,
            'status',
            AddSenderStatus.submitting,
          ),
          isA<AddSenderState>()
              .having((s) => s.status, 'status', AddSenderStatus.failure)
              .having((s) => s.errorMessage, 'errorMessage', 'Invalid sender'),
        ],
      );
    });
  });
}
