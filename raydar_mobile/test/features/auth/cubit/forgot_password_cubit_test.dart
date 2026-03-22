import 'package:bloc_test/bloc_test.dart';
import 'package:fake_async/fake_async.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/auth/cubit/forgot_password_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/forgot_password_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockAuthRepository repository;

  setUp(() {
    repository = MockAuthRepository();
  });

  ForgotPasswordCubit buildCubit() =>
      ForgotPasswordCubit(repository: repository);

  group('ForgotPasswordCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, ForgotPasswordStatus.initial);
      expect(cubit.state.email, '');
      expect(cubit.state.resendCooldown, 0);
      expect(cubit.state.isResending, isFalse);
      expect(cubit.state.resetToken, isNull);
      expect(cubit.state.errorMessage, isNull);
    });

    group('emailChanged', () {
      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'updates email',
        build: buildCubit,
        act: (cubit) => cubit.emailChanged('test@example.com'),
        expect: () => [
          isA<ForgotPasswordState>().having(
            (s) => s.email,
            'email',
            'test@example.com',
          ),
        ],
      );

      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'resets failure status to initial',
        build: buildCubit,
        seed: () => const ForgotPasswordState(
          status: ForgotPasswordStatus.failure,
          errorMessage: 'some error',
        ),
        act: (cubit) => cubit.emailChanged('test@example.com'),
        expect: () => [
          isA<ForgotPasswordState>()
              .having((s) => s.status, 'status', ForgotPasswordStatus.initial)
              .having((s) => s.email, 'email', 'test@example.com'),
        ],
      );

      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'does not change non-failure status',
        build: buildCubit,
        seed: () =>
            const ForgotPasswordState(status: ForgotPasswordStatus.codeSent),
        act: (cubit) => cubit.emailChanged('test@example.com'),
        expect: () => [
          isA<ForgotPasswordState>()
              .having((s) => s.status, 'status', ForgotPasswordStatus.codeSent)
              .having((s) => s.email, 'email', 'test@example.com'),
        ],
      );
    });

    group('requestReset', () {
      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'emits failure when email is invalid',
        build: buildCubit,
        seed: () => const ForgotPasswordState(email: 'not-valid'),
        act: (cubit) => cubit.requestReset(),
        expect: () => [
          isA<ForgotPasswordState>()
              .having((s) => s.status, 'status', ForgotPasswordStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Enter a valid email address.',
              ),
        ],
      );

      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'emits [sending, codeSent] on success',
        setUp: () {
          when(
            () => repository.requestPasswordReset(email: any(named: 'email')),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        seed: () => const ForgotPasswordState(email: 'test@example.com'),
        act: (cubit) => cubit.requestReset(),
        expect: () => [
          isA<ForgotPasswordState>().having(
            (s) => s.status,
            'status',
            ForgotPasswordStatus.sending,
          ),
          isA<ForgotPasswordState>()
              .having((s) => s.status, 'status', ForgotPasswordStatus.codeSent)
              .having((s) => s.resendCooldown, 'resendCooldown', 60),
        ],
        verify: (_) {
          verify(
            () => repository.requestPasswordReset(email: 'test@example.com'),
          ).called(1);
        },
      );

      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'emits [sending, failure] when API throws',
        setUp: () {
          when(
            () => repository.requestPasswordReset(email: any(named: 'email')),
          ).thenThrow(
            const ApiException(
              code: 'server_error',
              message: 'Something went wrong',
            ),
          );
        },
        build: buildCubit,
        seed: () => const ForgotPasswordState(email: 'test@example.com'),
        act: (cubit) => cubit.requestReset(),
        expect: () => [
          isA<ForgotPasswordState>().having(
            (s) => s.status,
            'status',
            ForgotPasswordStatus.sending,
          ),
          isA<ForgotPasswordState>()
              .having((s) => s.status, 'status', ForgotPasswordStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Something went wrong',
              ),
        ],
      );
    });

    group('resendCode', () {
      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'does nothing when canResend is false',
        build: buildCubit,
        seed: () => const ForgotPasswordState(
          email: 'test@example.com',
          status: ForgotPasswordStatus.codeSent,
          resendCooldown: 30,
        ),
        act: (cubit) => cubit.resendCode(),
        expect: () => [],
      );

      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'emits [isResending, reset cooldown] on success',
        setUp: () {
          when(
            () => repository.requestPasswordReset(email: any(named: 'email')),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        seed: () => const ForgotPasswordState(
          email: 'test@example.com',
          status: ForgotPasswordStatus.codeSent,
          resendCooldown: 0,
        ),
        act: (cubit) => cubit.resendCode(),
        expect: () => [
          isA<ForgotPasswordState>().having(
            (s) => s.isResending,
            'isResending',
            isTrue,
          ),
          isA<ForgotPasswordState>()
              .having((s) => s.isResending, 'isResending', isFalse)
              .having((s) => s.resendCooldown, 'resendCooldown', 60),
        ],
      );

      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'emits [isResending, failure] when API throws',
        setUp: () {
          when(
            () => repository.requestPasswordReset(email: any(named: 'email')),
          ).thenThrow(
            const ApiException(
              code: 'rate_limit',
              message: 'Too many attempts',
            ),
          );
        },
        build: buildCubit,
        seed: () => const ForgotPasswordState(
          email: 'test@example.com',
          status: ForgotPasswordStatus.codeSent,
          resendCooldown: 0,
        ),
        act: (cubit) => cubit.resendCode(),
        expect: () => [
          isA<ForgotPasswordState>().having(
            (s) => s.isResending,
            'isResending',
            isTrue,
          ),
          isA<ForgotPasswordState>()
              .having((s) => s.isResending, 'isResending', isFalse)
              .having((s) => s.status, 'status', ForgotPasswordStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Too many attempts',
              ),
        ],
      );
    });

    group('verifyCode', () {
      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'does nothing when code length is less than 6',
        build: buildCubit,
        seed: () => const ForgotPasswordState(
          email: 'test@example.com',
          status: ForgotPasswordStatus.codeSent,
        ),
        act: (cubit) => cubit.verifyCode('123'),
        expect: () => [],
      );

      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'does nothing when already verifying',
        build: buildCubit,
        seed: () => const ForgotPasswordState(
          email: 'test@example.com',
          status: ForgotPasswordStatus.verifying,
        ),
        act: (cubit) => cubit.verifyCode('123456'),
        expect: () => [],
      );

      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'emits [verifying, verified] with reset token on success',
        setUp: () {
          when(
            () => repository.verifyResetPin(
              email: any(named: 'email'),
              code: any(named: 'code'),
            ),
          ).thenAnswer((_) async => 'scoped-jwt-token');
        },
        build: buildCubit,
        seed: () => const ForgotPasswordState(
          email: 'test@example.com',
          status: ForgotPasswordStatus.codeSent,
        ),
        act: (cubit) => cubit.verifyCode('123456'),
        expect: () => [
          isA<ForgotPasswordState>().having(
            (s) => s.status,
            'status',
            ForgotPasswordStatus.verifying,
          ),
          isA<ForgotPasswordState>()
              .having((s) => s.status, 'status', ForgotPasswordStatus.verified)
              .having((s) => s.resetToken, 'resetToken', 'scoped-jwt-token'),
        ],
        verify: (_) {
          verify(
            () => repository.verifyResetPin(
              email: 'test@example.com',
              code: '123456',
            ),
          ).called(1);
        },
      );

      blocTest<ForgotPasswordCubit, ForgotPasswordState>(
        'emits [verifying, failure] when API throws',
        setUp: () {
          when(
            () => repository.verifyResetPin(
              email: any(named: 'email'),
              code: any(named: 'code'),
            ),
          ).thenThrow(
            const ApiException(
              code: 'invalid_code',
              message: 'Invalid or expired code',
            ),
          );
        },
        build: buildCubit,
        seed: () => const ForgotPasswordState(
          email: 'test@example.com',
          status: ForgotPasswordStatus.codeSent,
        ),
        act: (cubit) => cubit.verifyCode('999999'),
        expect: () => [
          isA<ForgotPasswordState>().having(
            (s) => s.status,
            'status',
            ForgotPasswordStatus.verifying,
          ),
          isA<ForgotPasswordState>()
              .having((s) => s.status, 'status', ForgotPasswordStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Invalid or expired code',
              ),
        ],
      );
    });

    group('countdown timer', () {
      test('decrements resendCooldown each second after requestReset', () {
        fakeAsync((async) {
          when(
            () => repository.requestPasswordReset(email: any(named: 'email')),
          ).thenAnswer((_) async {});

          final cubit = ForgotPasswordCubit(repository: repository);
          cubit.emit(const ForgotPasswordState(email: 'test@example.com'));
          cubit.requestReset();

          // Let the async requestReset complete
          async.flushMicrotasks();
          expect(cubit.state.status, ForgotPasswordStatus.codeSent);
          expect(cubit.state.resendCooldown, 60);

          async.elapse(const Duration(seconds: 3));
          expect(cubit.state.resendCooldown, 57);

          async.elapse(const Duration(seconds: 57));
          expect(cubit.state.resendCooldown, 0);
          expect(cubit.state.canResend, isTrue);

          cubit.close();
        });
      });
    });
  });
}
