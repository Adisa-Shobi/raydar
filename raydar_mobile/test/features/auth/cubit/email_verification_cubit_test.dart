import 'package:bloc_test/bloc_test.dart';
import 'package:fake_async/fake_async.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/auth/cubit/email_verification_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/email_verification_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockAuthRepository repository;

  setUp(() {
    repository = MockAuthRepository();
  });

  EmailVerificationCubit buildCubit() =>
      EmailVerificationCubit(repository: repository, email: 'test@example.com');

  group('EmailVerificationCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, EmailVerificationStatus.initial);
      expect(cubit.state.email, 'test@example.com');
      expect(cubit.state.resendCooldown, 60);
      expect(cubit.state.isResending, isFalse);
      expect(cubit.state.errorMessage, isNull);
      addTearDown(cubit.close);
    });

    group('verifyEmail', () {
      blocTest<EmailVerificationCubit, EmailVerificationState>(
        'does nothing when code length is less than 6',
        build: buildCubit,
        act: (cubit) => cubit.verifyEmail('123'),
        expect: () => [],
      );

      blocTest<EmailVerificationCubit, EmailVerificationState>(
        'does nothing when already loading',
        build: buildCubit,
        seed: () => const EmailVerificationState(
          email: 'test@example.com',
          status: EmailVerificationStatus.loading,
        ),
        act: (cubit) => cubit.verifyEmail('123456'),
        expect: () => [],
      );

      blocTest<EmailVerificationCubit, EmailVerificationState>(
        'emits [loading, success] on valid verification',
        setUp: () {
          when(
            () => repository.verifyEmail(
              email: any(named: 'email'),
              code: any(named: 'code'),
            ),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        act: (cubit) => cubit.verifyEmail('123456'),
        expect: () => [
          isA<EmailVerificationState>().having(
            (s) => s.status,
            'status',
            EmailVerificationStatus.loading,
          ),
          isA<EmailVerificationState>().having(
            (s) => s.status,
            'status',
            EmailVerificationStatus.success,
          ),
        ],
        verify: (_) {
          verify(
            () => repository.verifyEmail(
              email: 'test@example.com',
              code: '123456',
            ),
          ).called(1);
        },
      );

      blocTest<EmailVerificationCubit, EmailVerificationState>(
        'emits [loading, failure] when API throws',
        setUp: () {
          when(
            () => repository.verifyEmail(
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
        act: (cubit) => cubit.verifyEmail('999999'),
        expect: () => [
          isA<EmailVerificationState>().having(
            (s) => s.status,
            'status',
            EmailVerificationStatus.loading,
          ),
          isA<EmailVerificationState>()
              .having(
                (s) => s.status,
                'status',
                EmailVerificationStatus.failure,
              )
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Invalid or expired code',
              ),
        ],
      );
    });

    group('resendCode', () {
      blocTest<EmailVerificationCubit, EmailVerificationState>(
        'does nothing when canResend is false',
        build: buildCubit,
        seed: () => const EmailVerificationState(
          email: 'test@example.com',
          resendCooldown: 30,
        ),
        act: (cubit) => cubit.resendCode(),
        expect: () => [],
      );

      blocTest<EmailVerificationCubit, EmailVerificationState>(
        'emits [isResending, reset cooldown] on success',
        setUp: () {
          when(
            () => repository.resendVerification(email: any(named: 'email')),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        seed: () => const EmailVerificationState(
          email: 'test@example.com',
          resendCooldown: 0,
        ),
        act: (cubit) => cubit.resendCode(),
        expect: () => [
          isA<EmailVerificationState>().having(
            (s) => s.isResending,
            'isResending',
            isTrue,
          ),
          isA<EmailVerificationState>()
              .having((s) => s.isResending, 'isResending', isFalse)
              .having((s) => s.resendCooldown, 'resendCooldown', 60),
        ],
        verify: (_) {
          verify(
            () => repository.resendVerification(email: 'test@example.com'),
          ).called(1);
        },
      );

      blocTest<EmailVerificationCubit, EmailVerificationState>(
        'emits [isResending, failure] when API throws',
        setUp: () {
          when(
            () => repository.resendVerification(email: any(named: 'email')),
          ).thenThrow(
            const ApiException(
              code: 'rate_limit',
              message: 'Too many attempts',
            ),
          );
        },
        build: buildCubit,
        seed: () => const EmailVerificationState(
          email: 'test@example.com',
          resendCooldown: 0,
        ),
        act: (cubit) => cubit.resendCode(),
        expect: () => [
          isA<EmailVerificationState>().having(
            (s) => s.isResending,
            'isResending',
            isTrue,
          ),
          isA<EmailVerificationState>()
              .having((s) => s.isResending, 'isResending', isFalse)
              .having(
                (s) => s.status,
                'status',
                EmailVerificationStatus.failure,
              )
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Too many attempts',
              ),
        ],
      );
    });

    group('countdown timer', () {
      test('decrements resendCooldown each second', () {
        fakeAsync((async) {
          final cubit = EmailVerificationCubit(
            repository: repository,
            email: 'test@example.com',
          );

          expect(cubit.state.resendCooldown, 60);

          async.elapse(const Duration(seconds: 3));
          expect(cubit.state.resendCooldown, 57);

          async.elapse(const Duration(seconds: 57));
          expect(cubit.state.resendCooldown, 0);

          cubit.close();
        });
      });

      test('stops at zero', () {
        fakeAsync((async) {
          final cubit = EmailVerificationCubit(
            repository: repository,
            email: 'test@example.com',
          );

          async.elapse(const Duration(seconds: 60));
          expect(cubit.state.resendCooldown, 0);
          expect(cubit.state.canResend, isTrue);

          // Elapsing more time should not go negative
          async.elapse(const Duration(seconds: 5));
          expect(cubit.state.resendCooldown, 0);

          cubit.close();
        });
      });
    });
  });
}
