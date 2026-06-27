import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/api_exceptions.dart';
import 'package:raydar_mobile/features/auth/data/social_auth_service.dart';
import 'package:raydar_mobile/features/settings/cubit/pending_deletion_cubit.dart';
import 'package:raydar_mobile/features/settings/cubit/pending_deletion_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockAuthRepository repository;
  late MockAuthCubit authCubit;
  late MockSocialAuthService socialAuthService;

  final testUser = User(
    id: '123',
    email: 'test@example.com',
    provider: 'custom',
    emailVerified: true,
    onboardingComplete: true,
    notificationTopic: 'topic',
    createdAt: DateTime.now(),
  );

  setUpAll(() {
    registerFallbackValue(testUser);
    registerFallbackValue(SocialProvider.google);
  });

  setUp(() {
    repository = MockAuthRepository();
    authCubit = MockAuthCubit();
    socialAuthService = MockSocialAuthService();

    when(() => authCubit.logout()).thenAnswer((_) async {});
    when(() => authCubit.onAuthenticated(any())).thenReturn(null);
  });

  PendingDeletionCubit buildCubit() => PendingDeletionCubit(
    repository: repository,
    authCubit: authCubit,
    socialAuthService: socialAuthService,
  );

  group('PendingDeletionCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, PendingDeletionStatus.initial);
      expect(cubit.state.errorMessage, isNull);
      expect(cubit.state.password, '');
      expect(cubit.state.obscurePassword, isTrue);
      expect(cubit.state.showPasswordField, isFalse);
    });

    group('passwordChanged', () {
      blocTest<PendingDeletionCubit, PendingDeletionState>(
        'updates password and clears errorMessage',
        build: buildCubit,
        seed: () => const PendingDeletionState(errorMessage: 'error'),
        act: (c) => c.passwordChanged('secret123'),
        expect: () => [
          isA<PendingDeletionState>()
              .having((s) => s.password, 'password', 'secret123')
              .having((s) => s.errorMessage, 'errorMessage', isNull),
        ],
      );
    });

    group('togglePasswordVisibility', () {
      blocTest<PendingDeletionCubit, PendingDeletionState>(
        'flips obscurePassword',
        build: buildCubit,
        act: (c) => c.togglePasswordVisibility(),
        expect: () => [
          isA<PendingDeletionState>().having(
            (s) => s.obscurePassword,
            'obscure',
            isFalse,
          ),
        ],
      );
    });

    group('showPasswordField', () {
      blocTest<PendingDeletionCubit, PendingDeletionState>(
        'sets showPasswordField to true',
        build: buildCubit,
        act: (c) => c.showPasswordField(),
        expect: () => [
          isA<PendingDeletionState>().having(
            (s) => s.showPasswordField,
            'showPasswordField',
            isTrue,
          ),
        ],
      );
    });

    group('keepDeleting', () {
      blocTest<PendingDeletionCubit, PendingDeletionState>(
        'calls authCubit.logout',
        build: buildCubit,
        act: (c) => c.keepDeleting(),
        verify: (_) {
          verify(() => authCubit.logout()).called(1);
        },
      );
    });

    group('restoreWithPassword', () {
      blocTest<PendingDeletionCubit, PendingDeletionState>(
        'returns early if password is empty',
        build: buildCubit,
        seed: () => const PendingDeletionState(password: ''),
        act: (c) => c.restoreWithPassword('test@example.com'),
        expect: () => [],
        verify: (_) {
          verifyNever(
            () => repository.reactivate(
              email: any(named: 'email'),
              password: any(named: 'password'),
            ),
          );
        },
      );

      blocTest<PendingDeletionCubit, PendingDeletionState>(
        'emits loading -> success and calls onAuthenticated when successful',
        setUp: () {
          when(
            () => repository.reactivate(
              email: any(named: 'email'),
              password: any(named: 'password'),
            ),
          ).thenAnswer((_) async => testUser);
        },
        build: buildCubit,
        seed: () => const PendingDeletionState(password: 'secret'),
        act: (c) => c.restoreWithPassword('test@example.com'),
        expect: () => [
          isA<PendingDeletionState>().having(
            (s) => s.status,
            'status',
            PendingDeletionStatus.loading,
          ),
          isA<PendingDeletionState>().having(
            (s) => s.status,
            'status',
            PendingDeletionStatus.success,
          ),
        ],
        verify: (_) {
          verify(() => authCubit.onAuthenticated(testUser)).called(1);
        },
      );

      blocTest<PendingDeletionCubit, PendingDeletionState>(
        'emits loading -> failure on ApiException and clears password',
        setUp: () {
          when(
            () => repository.reactivate(
              email: any(named: 'email'),
              password: any(named: 'password'),
            ),
          ).thenThrow(
            const ApiException(
              code: 'AUTH_ERROR',
              message: 'Invalid credentials',
            ),
          );
        },
        build: buildCubit,
        seed: () => const PendingDeletionState(password: 'secret'),
        act: (c) => c.restoreWithPassword('test@example.com'),
        expect: () => [
          isA<PendingDeletionState>().having(
            (s) => s.status,
            'status',
            PendingDeletionStatus.loading,
          ),
          isA<PendingDeletionState>()
              .having((s) => s.status, 'status', PendingDeletionStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Invalid credentials',
              )
              .having((s) => s.password, 'password', ''),
        ],
      );

      blocTest<PendingDeletionCubit, PendingDeletionState>(
        'emits loading -> failure on unknown exception and clears password',
        setUp: () {
          when(
            () => repository.reactivate(
              email: any(named: 'email'),
              password: any(named: 'password'),
            ),
          ).thenThrow(Exception('Unknown error'));
        },
        build: buildCubit,
        seed: () => const PendingDeletionState(password: 'secret'),
        act: (c) => c.restoreWithPassword('test@example.com'),
        expect: () => [
          isA<PendingDeletionState>().having(
            (s) => s.status,
            'status',
            PendingDeletionStatus.loading,
          ),
          isA<PendingDeletionState>()
              .having((s) => s.status, 'status', PendingDeletionStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Sign-in failed. Please try again.',
              )
              .having((s) => s.password, 'password', ''),
        ],
      );
    });

    group('restoreWithSocial', () {
      final socialResult = SocialAuthResult(authCode: 'code', idToken: 'token');

      blocTest<PendingDeletionCubit, PendingDeletionState>(
        'emits loading -> success and calls onAuthenticated when successful',
        setUp: () {
          when(
            () => socialAuthService.getAuthCode(any()),
          ).thenAnswer((_) async => socialResult);
          when(
            () => repository.socialLogin(
              provider: any(named: 'provider'),
              code: any(named: 'code'),
              idToken: any(named: 'idToken'),
              reactivate: true,
            ),
          ).thenAnswer((_) async => testUser);
        },
        build: buildCubit,
        act: (c) => c.restoreWithSocial('google'),
        expect: () => [
          isA<PendingDeletionState>().having(
            (s) => s.status,
            'status',
            PendingDeletionStatus.loading,
          ),
          isA<PendingDeletionState>().having(
            (s) => s.status,
            'status',
            PendingDeletionStatus.success,
          ),
        ],
        verify: (_) {
          verify(() => authCubit.onAuthenticated(testUser)).called(1);
        },
      );

      blocTest<PendingDeletionCubit, PendingDeletionState>(
        'emits initial state when SocialAuthCanceledException is thrown',
        setUp: () {
          when(
            () => socialAuthService.getAuthCode(any()),
          ).thenThrow(SocialAuthCanceledException());
        },
        build: buildCubit,
        act: (c) => c.restoreWithSocial('google'),
        expect: () => [
          isA<PendingDeletionState>().having(
            (s) => s.status,
            'status',
            PendingDeletionStatus.loading,
          ),
          isA<PendingDeletionState>().having(
            (s) => s.status,
            'status',
            PendingDeletionStatus.initial,
          ),
        ],
      );

      blocTest<PendingDeletionCubit, PendingDeletionState>(
        'emits loading -> failure on ApiException and clears password',
        setUp: () {
          when(
            () => socialAuthService.getAuthCode(any()),
          ).thenAnswer((_) async => socialResult);
          when(
            () => repository.socialLogin(
              provider: any(named: 'provider'),
              code: any(named: 'code'),
              idToken: any(named: 'idToken'),
              reactivate: true,
            ),
          ).thenThrow(
            const ApiException(
              code: 'PROVIDER_ERROR',
              message: 'Provider error',
            ),
          );
        },
        build: buildCubit,
        seed: () => const PendingDeletionState(password: 'secret'),
        act: (c) => c.restoreWithSocial('google'),
        expect: () => [
          isA<PendingDeletionState>().having(
            (s) => s.status,
            'status',
            PendingDeletionStatus.loading,
          ),
          isA<PendingDeletionState>()
              .having((s) => s.status, 'status', PendingDeletionStatus.failure)
              .having((s) => s.errorMessage, 'errorMessage', 'Provider error')
              .having((s) => s.password, 'password', ''),
        ],
      );

      blocTest<PendingDeletionCubit, PendingDeletionState>(
        'emits loading -> failure on unknown exception and clears password',
        setUp: () {
          when(
            () => socialAuthService.getAuthCode(any()),
          ).thenThrow(Exception('Unknown error'));
        },
        build: buildCubit,
        seed: () => const PendingDeletionState(password: 'secret'),
        act: (c) => c.restoreWithSocial('google'),
        expect: () => [
          isA<PendingDeletionState>().having(
            (s) => s.status,
            'status',
            PendingDeletionStatus.loading,
          ),
          isA<PendingDeletionState>()
              .having((s) => s.status, 'status', PendingDeletionStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Sign-in failed. Please try again.',
              )
              .having((s) => s.password, 'password', ''),
        ],
      );
    });
  });
}
