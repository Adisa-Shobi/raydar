import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockAuthRepository repository;
  late MockNotificationService notifications;

  setUp(() {
    repository = MockAuthRepository();
    notifications = MockNotificationService();
    when(() => notifications.attachTo(any())).thenAnswer((_) async {});
    when(() => notifications.detach()).thenAnswer((_) async {});
  });

  AuthCubit buildCubit() =>
      AuthCubit(repository: repository, notifications: notifications);

  group('AuthCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, AuthStatus.unknown);
      expect(cubit.state.user, isNull);
    });

    group('checkAuthStatus', () {
      blocTest<AuthCubit, AuthState>(
        'emits authenticated when session exists',
        setUp: () {
          when(
            () => repository.hasExistingSession(),
          ).thenAnswer((_) async => true);
          when(
            () => repository.getStoredUser(),
          ).thenAnswer((_) async => testUser);
        },
        build: buildCubit,
        act: (cubit) => cubit.checkAuthStatus(),
        expect: () => [
          isA<AuthState>()
              .having((s) => s.status, 'status', AuthStatus.authenticated)
              .having((s) => s.user, 'user', testUser),
        ],
      );

      blocTest<AuthCubit, AuthState>(
        'emits unauthenticated when no session',
        setUp: () {
          when(
            () => repository.hasExistingSession(),
          ).thenAnswer((_) async => false);
        },
        build: buildCubit,
        act: (cubit) => cubit.checkAuthStatus(),
        expect: () => [
          isA<AuthState>()
              .having((s) => s.status, 'status', AuthStatus.unauthenticated)
              .having((s) => s.user, 'user', isNull),
        ],
      );

      blocTest<AuthCubit, AuthState>(
        'attaches notification topic when session is restored',
        setUp: () {
          when(
            () => repository.hasExistingSession(),
          ).thenAnswer((_) async => true);
          when(
            () => repository.getStoredUser(),
          ).thenAnswer((_) async => testUser);
        },
        build: buildCubit,
        act: (cubit) => cubit.checkAuthStatus(),
        verify: (_) {
          verify(
            () => notifications.attachTo(testUser.notificationTopic),
          ).called(1);
          verifyNever(() => notifications.detach());
        },
      );
    });

    group('onAuthenticated', () {
      blocTest<AuthCubit, AuthState>(
        'emits authenticated with user and attaches topic',
        build: buildCubit,
        act: (cubit) => cubit.onAuthenticated(testUser),
        expect: () => [
          isA<AuthState>()
              .having((s) => s.status, 'status', AuthStatus.authenticated)
              .having((s) => s.user, 'user', testUser),
        ],
        verify: (_) {
          verify(
            () => notifications.attachTo(testUser.notificationTopic),
          ).called(1);
        },
      );
    });

    group('onUnauthenticated', () {
      blocTest<AuthCubit, AuthState>(
        'emits unauthenticated with no user and detaches',
        build: buildCubit,
        seed: () => AuthState(status: AuthStatus.authenticated, user: testUser),
        act: (cubit) => cubit.onUnauthenticated(),
        expect: () => [
          isA<AuthState>()
              .having((s) => s.status, 'status', AuthStatus.unauthenticated)
              .having((s) => s.user, 'user', isNull),
        ],
        verify: (_) {
          verify(() => notifications.detach()).called(1);
        },
      );
    });

    group('markOnboardingComplete', () {
      blocTest<AuthCubit, AuthState>(
        'updates user onboardingComplete flag',
        setUp: () {
          when(
            () => repository.setOnboardingComplete(),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        seed: () => AuthState(status: AuthStatus.authenticated, user: testUser),
        act: (cubit) => cubit.markOnboardingComplete(),
        expect: () => [
          isA<AuthState>().having(
            (s) => s.user?.onboardingComplete,
            'onboardingComplete',
            isTrue,
          ),
        ],
        verify: (_) {
          verify(() => repository.setOnboardingComplete()).called(1);
        },
      );

      blocTest<AuthCubit, AuthState>(
        'does not emit when user is null',
        setUp: () {
          when(
            () => repository.setOnboardingComplete(),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        act: (cubit) => cubit.markOnboardingComplete(),
        expect: () => <AuthState>[],
        verify: (_) {
          verify(() => repository.setOnboardingComplete()).called(1);
        },
      );
    });

    group('logout', () {
      blocTest<AuthCubit, AuthState>(
        'emits [loggingOut, unauthenticated] and detaches notifications',
        setUp: () {
          when(() => repository.logout()).thenAnswer((_) async {});
        },
        build: buildCubit,
        seed: () => AuthState(status: AuthStatus.authenticated, user: testUser),
        act: (cubit) => cubit.logout(),
        expect: () => [
          isA<AuthState>().having(
            (s) => s.status,
            'status',
            AuthStatus.loggingOut,
          ),
          isA<AuthState>()
              .having((s) => s.status, 'status', AuthStatus.unauthenticated)
              .having((s) => s.user, 'user', isNull),
        ],
        verify: (_) {
          verify(() => repository.logout()).called(1);
          verify(() => notifications.detach()).called(1);
        },
      );
    });
  });
}
