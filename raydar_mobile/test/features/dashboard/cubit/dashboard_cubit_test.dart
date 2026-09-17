import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/core/native/native_config.dart';
import 'package:raydar_mobile/features/dashboard/cubit/dashboard_cubit.dart';
import 'package:raydar_mobile/features/dashboard/cubit/dashboard_state.dart';

import '../../../helpers/mocks.dart';

class MockNativeConfig extends Mock implements NativeConfig {}

void main() {
  late MockDashboardRepository repository;
  late MockAppEventBus appEventBus;
  late MockActivationTracker activationTracker;
  late MockNativeConfig nativeConfig;

  setUpAll(() {
    registerFallbackValue(testDashboardOverview);
  });

  setUp(() {
    repository = MockDashboardRepository();
    appEventBus = MockAppEventBus();
    activationTracker = MockActivationTracker();
    nativeConfig = MockNativeConfig();
    when(
      () => appEventBus.on<AppEvent>(),
    ).thenAnswer((_) => const Stream.empty());
    when(
      () => activationTracker.trackFirstTransactionSeen(),
    ).thenAnswer((_) async {});
    when(
      () => nativeConfig.publishFromOverview(any()),
    ).thenAnswer((_) async {});
  });

  DashboardCubit buildCubit() => DashboardCubit(
    repository: repository,
    appEventBus: appEventBus,
    activationTracker: activationTracker,
    nativeConfig: nativeConfig,
  );

  group('DashboardCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, DashboardStatus.initial);
      expect(cubit.state.overview, isNull);
      expect(cubit.state.errorMessage, isNull);
      expect(cubit.state.isEmpty, isFalse);
    });

    group('loadDashboard', () {
      blocTest<DashboardCubit, DashboardState>(
        'emits [loading, loaded] on success',
        setUp: () {
          when(
            () => repository.fetchOverview(),
          ).thenAnswer((_) async => testDashboardOverview);
        },
        build: buildCubit,
        act: (cubit) => cubit.loadDashboard(),
        expect: () => [
          isA<DashboardState>().having(
            (s) => s.status,
            'status',
            DashboardStatus.loading,
          ),
          isA<DashboardState>()
              .having((s) => s.status, 'status', DashboardStatus.loaded)
              .having((s) => s.overview, 'overview', isNotNull),
        ],
      );

      blocTest<DashboardCubit, DashboardState>(
        'emits [loading, failure] on API error',
        setUp: () {
          when(() => repository.fetchOverview()).thenThrow(
            const ApiException(code: 'INTERNAL_ERROR', message: 'Server error'),
          );
        },
        build: buildCubit,
        act: (cubit) => cubit.loadDashboard(),
        expect: () => [
          isA<DashboardState>().having(
            (s) => s.status,
            'status',
            DashboardStatus.loading,
          ),
          isA<DashboardState>()
              .having((s) => s.status, 'status', DashboardStatus.failure)
              .having((s) => s.errorMessage, 'errorMessage', 'Server error'),
        ],
      );

      blocTest<DashboardCubit, DashboardState>(
        'emits loaded with empty overview when no data',
        setUp: () {
          when(
            () => repository.fetchOverview(),
          ).thenAnswer((_) async => testEmptyDashboardOverview);
        },
        build: buildCubit,
        act: (cubit) => cubit.loadDashboard(),
        expect: () => [
          isA<DashboardState>().having(
            (s) => s.status,
            'status',
            DashboardStatus.loading,
          ),
          isA<DashboardState>()
              .having((s) => s.status, 'status', DashboardStatus.loaded)
              .having((s) => s.isEmpty, 'isEmpty', isTrue),
        ],
      );
    });

    group('refresh', () {
      blocTest<DashboardCubit, DashboardState>(
        'emits loaded with new data on success',
        setUp: () {
          when(
            () => repository.fetchOverview(),
          ).thenAnswer((_) async => testDashboardOverview);
        },
        build: buildCubit,
        seed: () => DashboardState(
          status: DashboardStatus.loaded,
          overview: testEmptyDashboardOverview,
        ),
        act: (cubit) => cubit.refresh(),
        expect: () => [
          isA<DashboardState>()
              .having((s) => s.status, 'status', DashboardStatus.loaded)
              .having(
                (s) => s.overview!.recentTransactions,
                'transactions',
                hasLength(2),
              ),
        ],
      );

      blocTest<DashboardCubit, DashboardState>(
        'keeps existing data on refresh failure',
        setUp: () {
          when(() => repository.fetchOverview()).thenThrow(
            const ApiException(code: 'NETWORK_ERROR', message: 'No connection'),
          );
        },
        build: buildCubit,
        seed: () => DashboardState(
          status: DashboardStatus.loaded,
          overview: testDashboardOverview,
        ),
        act: (cubit) => cubit.refresh(),
        expect: () => [
          isA<DashboardState>()
              .having((s) => s.overview, 'overview', isNotNull)
              .having((s) => s.errorMessage, 'errorMessage', 'No connection'),
        ],
      );
    });
  });
}
