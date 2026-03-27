import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/onboarding/cubit/email_connect_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/email_connect_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  late MockOnboardingRepository repository;

  setUp(() {
    repository = MockOnboardingRepository();
  });

  /// Stubs the init calls that fire in the constructor.
  void stubInitSuccess({List<String> connected = const []}) {
    when(
      () => repository.fetchEmailProviders(),
    ).thenAnswer((_) async => testEmailProviders);
    when(
      () => repository.checkConnectionStatus(),
    ).thenAnswer((_) async => connected);
  }

  /// Waits for init to finish loading providers before proceeding.
  Future<void> waitForInit(EmailConnectCubit cubit) async {
    if (!cubit.state.isLoadingProviders) return;
    await cubit.stream.firstWhere((s) => !s.isLoadingProviders);
  }

  EmailConnectCubit buildCubit() => EmailConnectCubit(repository: repository);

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
        setUp: () => stubInitSuccess(connected: ['gmail']),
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
              .having((s) => s.connectedProviders, 'connectedProviders', {
                'gmail',
              }),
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
        'removes provider from connected set on success',
        setUp: () {
          stubInitSuccess(connected: ['gmail']);
          when(
            () => repository.disconnectProvider(any()),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        act: (cubit) async {
          await waitForInit(cubit);
          cubit.disconnectProvider('google');
        },
        wait: const Duration(milliseconds: 50),
        skip: 1, // skip init emission
        expect: () => [
          // disconnecting starts
          isA<EmailConnectState>().having(
            (s) => s.disconnectingProvider,
            'disconnectingProvider',
            'google',
          ),
          // disconnect completes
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
          stubInitSuccess(connected: ['outlook']);
          when(
            () => repository.disconnectProvider(any()),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        act: (cubit) async {
          await waitForInit(cubit);
          cubit.disconnectProvider('outlook');
        },
        wait: const Duration(milliseconds: 50),
        skip: 1, // skip init emission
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
          stubInitSuccess(connected: ['gmail']);
          when(() => repository.disconnectProvider(any())).thenThrow(
            const ApiException(code: '404', message: 'No connection found'),
          );
        },
        build: buildCubit,
        act: (cubit) async {
          await waitForInit(cubit);
          cubit.disconnectProvider('google');
        },
        wait: const Duration(milliseconds: 50),
        skip: 1, // skip init emission
        expect: () => [
          // disconnecting starts
          isA<EmailConnectState>().having(
            (s) => s.disconnectingProvider,
            'disconnectingProvider',
            'google',
          ),
          // failure, provider still connected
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
              .having((s) => s.connectedProviders, 'connectedProviders', {
                'gmail',
              }),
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
        skip: 1, // skip init emission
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
