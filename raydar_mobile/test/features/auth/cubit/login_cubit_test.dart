import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/auth/cubit/login_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/login_state.dart';
import 'package:raydar_mobile/core/network/api_exceptions.dart';
import 'package:raydar_mobile/features/auth/data/social_auth_service.dart';
import 'package:raydar_mobile/core/models/models.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockAuthRepository repository;
  late MockAuthCubit authCubit;
  late MockSocialAuthService socialAuthService;

  setUp(() {
    repository = MockAuthRepository();
    authCubit = MockAuthCubit();
    socialAuthService = MockSocialAuthService();
  });

  LoginCubit buildCubit() => LoginCubit(
    repository: repository,
    authCubit: authCubit,
    socialAuthService: socialAuthService,
  );

  group('LoginCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state, const LoginState());
      expect(cubit.state.status, LoginStatus.initial);
      expect(cubit.state.email, '');
      expect(cubit.state.password, '');
      expect(cubit.state.obscurePassword, isTrue);
    });

    group('emailChanged', () {
      blocTest<LoginCubit, LoginState>(
        'updates email and resets status',
        build: buildCubit,
        act: (cubit) => cubit.emailChanged('test@example.com'),
        expect: () => [
          isA<LoginState>()
              .having((s) => s.email, 'email', 'test@example.com')
              .having((s) => s.status, 'status', LoginStatus.initial),
        ],
      );
    });

    group('passwordChanged', () {
      blocTest<LoginCubit, LoginState>(
        'updates password and resets status',
        build: buildCubit,
        act: (cubit) => cubit.passwordChanged('secret123'),
        expect: () => [
          isA<LoginState>()
              .having((s) => s.password, 'password', 'secret123')
              .having((s) => s.status, 'status', LoginStatus.initial),
        ],
      );
    });

    group('togglePasswordVisibility', () {
      blocTest<LoginCubit, LoginState>(
        'flips obscurePassword',
        build: buildCubit,
        act: (cubit) => cubit.togglePasswordVisibility(),
        expect: () => [
          isA<LoginState>().having(
            (s) => s.obscurePassword,
            'obscurePassword',
            isFalse,
          ),
        ],
      );
    });

    group('login', () {
      blocTest<LoginCubit, LoginState>(
        'emits failure when email is empty',
        build: buildCubit,
        seed: () => const LoginState(password: 'secret123'),
        act: (cubit) => cubit.login(),
        expect: () => [
          isA<LoginState>()
              .having((s) => s.status, 'status', LoginStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Email is required.',
              ),
        ],
      );

      blocTest<LoginCubit, LoginState>(
        'emits failure when email is invalid',
        build: buildCubit,
        seed: () =>
            const LoginState(email: 'not-an-email', password: 'secret123'),
        act: (cubit) => cubit.login(),
        expect: () => [
          isA<LoginState>()
              .having((s) => s.status, 'status', LoginStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Enter a valid email address.',
              ),
        ],
      );

      blocTest<LoginCubit, LoginState>(
        'emits failure when password is empty',
        build: buildCubit,
        seed: () => const LoginState(email: 'test@example.com'),
        act: (cubit) => cubit.login(),
        expect: () => [
          isA<LoginState>()
              .having((s) => s.status, 'status', LoginStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Password is required.',
              ),
        ],
      );

      blocTest<LoginCubit, LoginState>(
        'emits [loading, success] on valid login',
        setUp: () {
          when(
            () => repository.login(
              email: any(named: 'email'),
              password: any(named: 'password'),
            ),
          ).thenAnswer((_) async => testUser);
        },
        build: buildCubit,
        seed: () =>
            const LoginState(email: 'test@example.com', password: 'secret123'),
        act: (cubit) => cubit.login(),
        expect: () => [
          isA<LoginState>().having(
            (s) => s.status,
            'status',
            LoginStatus.loading,
          ),
          isA<LoginState>().having(
            (s) => s.status,
            'status',
            LoginStatus.success,
          ),
        ],
        verify: (_) {
          verify(() => authCubit.onAuthenticated(testUser)).called(1);
        },
      );

      blocTest<LoginCubit, LoginState>(
        'emits [loading, failure] when API throws',
        setUp: () {
          when(
            () => repository.login(
              email: any(named: 'email'),
              password: any(named: 'password'),
            ),
          ).thenThrow(
            const ApiException(
              code: '401',
              message: 'Invalid email or password',
            ),
          );
        },
        build: buildCubit,
        seed: () =>
            const LoginState(email: 'test@example.com', password: 'wrong'),
        act: (cubit) => cubit.login(),
        expect: () => [
          isA<LoginState>().having(
            (s) => s.status,
            'status',
            LoginStatus.loading,
          ),
          isA<LoginState>()
              .having((s) => s.status, 'status', LoginStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Invalid email or password',
              ),
        ],
      );

      blocTest<LoginCubit, LoginState>(
        'emits [loading, pendingDeletion] when login throws AccountPendingDeletionException',
        setUp: () {
          final purgeAt = DateTime(2026, 7, 24);
          when(
            () => repository.login(
              email: any(named: 'email'),
              password: any(named: 'password'),
            ),
          ).thenThrow(
            AccountPendingDeletionException(
              purgeAt: purgeAt,
              message: 'Account pending deletion',
            ),
          );
        },
        build: buildCubit,
        seed: () =>
            const LoginState(email: 'test@example.com', password: 'secret123'),
        act: (cubit) => cubit.login(),
        expect: () => [
          isA<LoginState>().having(
            (s) => s.status,
            'status',
            LoginStatus.loading,
          ),
          isA<LoginState>()
              .having((s) => s.status, 'status', LoginStatus.pendingDeletion)
              .having(
                (s) => s.pendingDeletionPurgeAt,
                'purgeAt',
                DateTime(2026, 7, 24),
              )
              .having((s) => s.pendingDeletionProvider, 'provider', 'custom'),
        ],
      );
    });

    group('loginWithSocial', () {
      blocTest<LoginCubit, LoginState>(
        'emits [loading, initial] when user cancels',
        setUp: () {
          when(
            () => socialAuthService.getAuthCode(SocialProvider.google),
          ).thenThrow(SocialAuthCanceledException());
        },
        build: buildCubit,
        act: (cubit) => cubit.loginWithSocial(SocialProvider.google),
        expect: () => [
          isA<LoginState>().having(
            (s) => s.status,
            'status',
            LoginStatus.loading,
          ),
          isA<LoginState>().having(
            (s) => s.status,
            'status',
            LoginStatus.initial,
          ),
        ],
      );

      blocTest<LoginCubit, LoginState>(
        'emits [loading, failure] on other errors',
        setUp: () {
          when(
            () => socialAuthService.getAuthCode(SocialProvider.google),
          ).thenThrow(Exception('Some error'));
        },
        build: buildCubit,
        act: (cubit) => cubit.loginWithSocial(SocialProvider.google),
        expect: () => [
          isA<LoginState>().having(
            (s) => s.status,
            'status',
            LoginStatus.loading,
          ),
          isA<LoginState>()
              .having((s) => s.status, 'status', LoginStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Sign-in failed. Please try again.',
              ),
        ],
      );

      blocTest<LoginCubit, LoginState>(
        'emits [loading, success] on valid flow',
        setUp: () {
          when(
            () => socialAuthService.getAuthCode(SocialProvider.google),
          ).thenAnswer(
            (_) async => const SocialAuthResult(authCode: 'auth-code-123'),
          );
          when(
            () => repository.socialLogin(
              provider: any(named: 'provider'),
              code: any(named: 'code'),
            ),
          ).thenAnswer((_) async => testUser);
        },
        build: buildCubit,
        act: (cubit) => cubit.loginWithSocial(SocialProvider.google),
        expect: () => [
          isA<LoginState>().having(
            (s) => s.status,
            'status',
            LoginStatus.loading,
          ),
          isA<LoginState>().having(
            (s) => s.status,
            'status',
            LoginStatus.success,
          ),
        ],
        verify: (_) {
          verify(() => authCubit.onAuthenticated(testUser)).called(1);
        },
      );

      blocTest<LoginCubit, LoginState>(
        'emits [loading, pendingDeletion] when login throws AccountPendingDeletionException',
        setUp: () {
          final purgeAt = DateTime(2026, 7, 24);
          when(
            () => socialAuthService.getAuthCode(SocialProvider.google),
          ).thenAnswer(
            (_) async => const SocialAuthResult(authCode: 'auth-code-123'),
          );
          when(
            () => repository.socialLogin(
              provider: any(named: 'provider'),
              code: any(named: 'code'),
            ),
          ).thenThrow(
            AccountPendingDeletionException(
              purgeAt: purgeAt,
              message: 'Account pending deletion',
            ),
          );
        },
        build: buildCubit,
        act: (cubit) => cubit.loginWithSocial(SocialProvider.google),
        expect: () => [
          isA<LoginState>().having(
            (s) => s.status,
            'status',
            LoginStatus.loading,
          ),
          isA<LoginState>()
              .having((s) => s.status, 'status', LoginStatus.pendingDeletion)
              .having(
                (s) => s.pendingDeletionPurgeAt,
                'purgeAt',
                DateTime(2026, 7, 24),
              )
              .having((s) => s.pendingDeletionProvider, 'provider', 'google'),
        ],
      );
    });
  });
}
