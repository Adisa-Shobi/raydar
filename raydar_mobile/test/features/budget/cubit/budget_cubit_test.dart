import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/features/budget/cubit/budget_cubit.dart';
import 'package:raydar_mobile/features/budget/cubit/budget_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockBudgetRepository repository;
  late MockAppEventBus appEventBus;

  setUp(() {
    repository = MockBudgetRepository();
    appEventBus = MockAppEventBus();
    when(
      () => appEventBus.on<AppEvent>(),
    ).thenAnswer((_) => const Stream.empty());
  });

  BudgetCubit buildCubit() =>
      BudgetCubit(repository: repository, appEventBus: appEventBus);

  group('BudgetCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, BudgetViewStatus.initial);
      expect(cubit.state.overview, isNull);
      expect(cubit.state.errorMessage, isNull);
    });

    group('loadBudget', () {
      blocTest<BudgetCubit, BudgetState>(
        'emits [loading, loaded] on success',
        setUp: () {
          when(
            () => repository.fetchOverview(),
          ).thenAnswer((_) async => testBudgetOverview);
        },
        build: buildCubit,
        act: (cubit) => cubit.loadBudget(),
        expect: () => [
          isA<BudgetState>().having(
            (s) => s.status,
            'status',
            BudgetViewStatus.loading,
          ),
          isA<BudgetState>()
              .having((s) => s.status, 'status', BudgetViewStatus.loaded)
              .having((s) => s.overview, 'overview', isNotNull),
        ],
      );

      blocTest<BudgetCubit, BudgetState>(
        'emits [loading, failure] on API error',
        setUp: () {
          when(() => repository.fetchOverview()).thenThrow(
            const ApiException(code: 'INTERNAL_ERROR', message: 'Server error'),
          );
        },
        build: buildCubit,
        act: (cubit) => cubit.loadBudget(),
        expect: () => [
          isA<BudgetState>().having(
            (s) => s.status,
            'status',
            BudgetViewStatus.loading,
          ),
          isA<BudgetState>()
              .having((s) => s.status, 'status', BudgetViewStatus.failure)
              .having((s) => s.errorMessage, 'errorMessage', 'Server error'),
        ],
      );
    });

    group('refresh', () {
      blocTest<BudgetCubit, BudgetState>(
        'emits loaded with new data on success',
        setUp: () {
          when(
            () => repository.fetchOverview(),
          ).thenAnswer((_) async => testBudgetOverview);
        },
        build: buildCubit,
        seed: () => const BudgetState(status: BudgetViewStatus.loaded),
        act: (cubit) => cubit.refresh(),
        expect: () => [
          isA<BudgetState>()
              .having((s) => s.status, 'status', BudgetViewStatus.loaded)
              .having((s) => s.overview, 'overview', testBudgetOverview),
        ],
      );

      blocTest<BudgetCubit, BudgetState>(
        'keeps existing data on refresh failure',
        setUp: () {
          when(() => repository.fetchOverview()).thenThrow(
            const ApiException(code: 'NETWORK_ERROR', message: 'No connection'),
          );
        },
        build: buildCubit,
        seed: () => BudgetState(
          status: BudgetViewStatus.loaded,
          overview: testBudgetOverview,
        ),
        act: (cubit) => cubit.refresh(),
        expect: () => [
          isA<BudgetState>()
              .having((s) => s.overview, 'overview', isNotNull)
              .having((s) => s.errorMessage, 'errorMessage', 'No connection'),
        ],
      );

      blocTest<BudgetCubit, BudgetState>(
        'refetches on DataRefreshRequestedEvent',
        setUp: () {
          appEventBus = MockAppEventBus();
          when(
            () => appEventBus.on<AppEvent>(),
          ).thenAnswer((_) => Stream.value(const DataRefreshRequestedEvent()));
          when(
            () => repository.fetchOverview(),
          ).thenAnswer((_) async => testBudgetOverview);
        },
        build: () =>
            BudgetCubit(repository: repository, appEventBus: appEventBus),
        expect: () => [
          isA<BudgetState>()
              .having((s) => s.status, 'status', BudgetViewStatus.loaded)
              .having((s) => s.overview, 'overview', testBudgetOverview),
        ],
      );
    });
  });
}
