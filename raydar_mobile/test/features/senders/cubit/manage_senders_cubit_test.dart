import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/senders/cubit/manage_senders_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/manage_senders_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockSenderRepository repository;

  setUp(() {
    repository = MockSenderRepository();
  });

  ManageSendersCubit buildCubit() => ManageSendersCubit(repository: repository);

  group('ManageSendersCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, ManageSendersStatus.initial);
      expect(cubit.state.senders, isEmpty);
      expect(cubit.state.errorMessage, isNull);
      expect(cubit.state.activeCount, 0);
    });

    group('loadSenders', () {
      blocTest<ManageSendersCubit, ManageSendersState>(
        'emits [loading, success] with senders on success',
        setUp: () {
          when(
            () => repository.fetchSenders(),
          ).thenAnswer((_) async => testSenders);
        },
        build: buildCubit,
        act: (cubit) => cubit.loadSenders(),
        expect: () => [
          isA<ManageSendersState>().having(
            (s) => s.status,
            'status',
            ManageSendersStatus.loading,
          ),
          isA<ManageSendersState>()
              .having((s) => s.status, 'status', ManageSendersStatus.success)
              .having((s) => s.senders.length, 'senders.length', 2),
        ],
      );

      blocTest<ManageSendersCubit, ManageSendersState>(
        'emits [loading, failure] on API error',
        setUp: () {
          when(
            () => repository.fetchSenders(),
          ).thenThrow(const ApiException(code: '500', message: 'Server error'));
        },
        build: buildCubit,
        act: (cubit) => cubit.loadSenders(),
        expect: () => [
          isA<ManageSendersState>().having(
            (s) => s.status,
            'status',
            ManageSendersStatus.loading,
          ),
          isA<ManageSendersState>()
              .having((s) => s.status, 'status', ManageSendersStatus.failure)
              .having((s) => s.errorMessage, 'errorMessage', 'Server error'),
        ],
      );
    });

    group('toggleActive', () {
      blocTest<ManageSendersCubit, ManageSendersState>(
        'optimistically toggles sender active status',
        setUp: () {
          when(
            () => repository.updateSender(
              any(),
              isActive: any(named: 'isActive'),
            ),
          ).thenAnswer((_) async => testSender.copyWith(isActive: false));
        },
        build: buildCubit,
        seed: () => ManageSendersState(
          status: ManageSendersStatus.success,
          senders: testSenders,
        ),
        act: (cubit) => cubit.toggleActive('sender-1'),
        expect: () => [
          isA<ManageSendersState>().having(
            (s) => s.senders.first.isActive,
            'first sender isActive',
            isFalse,
          ),
        ],
      );

      blocTest<ManageSendersCubit, ManageSendersState>(
        'reverts on API failure',
        setUp: () {
          when(
            () => repository.updateSender(
              any(),
              isActive: any(named: 'isActive'),
            ),
          ).thenThrow(
            const ApiException(code: '500', message: 'Update failed'),
          );
        },
        build: buildCubit,
        seed: () => ManageSendersState(
          status: ManageSendersStatus.success,
          senders: testSenders,
        ),
        act: (cubit) => cubit.toggleActive('sender-1'),
        expect: () => [
          // Optimistic update
          isA<ManageSendersState>().having(
            (s) => s.senders.first.isActive,
            'first sender isActive',
            isFalse,
          ),
          // Revert
          isA<ManageSendersState>()
              .having(
                (s) => s.senders.first.isActive,
                'first sender isActive',
                isTrue,
              )
              .having((s) => s.errorMessage, 'errorMessage', 'Update failed'),
        ],
      );

      blocTest<ManageSendersCubit, ManageSendersState>(
        'does nothing for unknown sender id',
        build: buildCubit,
        seed: () => ManageSendersState(
          status: ManageSendersStatus.success,
          senders: testSenders,
        ),
        act: (cubit) => cubit.toggleActive('nonexistent'),
        expect: () => [],
      );
    });

    group('deleteSender', () {
      blocTest<ManageSendersCubit, ManageSendersState>(
        'optimistically removes sender from list',
        setUp: () {
          when(() => repository.deleteSender(any())).thenAnswer((_) async {});
        },
        build: buildCubit,
        seed: () => ManageSendersState(
          status: ManageSendersStatus.success,
          senders: testSenders,
        ),
        act: (cubit) => cubit.deleteSender('sender-1'),
        expect: () => [
          isA<ManageSendersState>()
              .having((s) => s.senders.length, 'senders.length', 1)
              .having(
                (s) => s.senders.first.id,
                'remaining sender id',
                'sender-2',
              ),
        ],
      );

      blocTest<ManageSendersCubit, ManageSendersState>(
        'reverts list on API failure',
        setUp: () {
          when(() => repository.deleteSender(any())).thenThrow(
            const ApiException(code: '500', message: 'Delete failed'),
          );
        },
        build: buildCubit,
        seed: () => ManageSendersState(
          status: ManageSendersStatus.success,
          senders: testSenders,
        ),
        act: (cubit) => cubit.deleteSender('sender-1'),
        expect: () => [
          // Optimistic removal
          isA<ManageSendersState>().having(
            (s) => s.senders.length,
            'senders.length',
            1,
          ),
          // Revert
          isA<ManageSendersState>()
              .having((s) => s.senders.length, 'senders.length', 2)
              .having((s) => s.errorMessage, 'errorMessage', 'Delete failed'),
        ],
      );
    });

    group('activeCount', () {
      test('counts only active senders', () {
        final state = ManageSendersState(senders: testSenders);
        // testSenders: sender-1 is active, sender-2 is inactive
        expect(state.activeCount, 1);
      });
    });
  });
}
