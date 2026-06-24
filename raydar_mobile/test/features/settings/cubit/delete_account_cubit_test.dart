import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/api_exceptions.dart';
import 'package:raydar_mobile/features/settings/cubit/delete_account_cubit.dart';
import 'package:raydar_mobile/features/settings/cubit/delete_account_state.dart';
import 'package:raydar_mobile/features/settings/data/account_repository.dart';

import '../../../helpers/mocks.dart';

const _purgeAt = '2026-07-24T00:00:00.000Z';

void main() {
  late MockAccountRepository repository;
  late MockAuthCubit authCubit;

  setUp(() {
    repository = MockAccountRepository();
    authCubit = MockAuthCubit();
    when(() => authCubit.logout()).thenAnswer((_) async {});
  });

  DeleteAccountCubit buildPasswordCubit() => DeleteAccountCubit(
    repository: repository,
    authCubit: authCubit,
    hasPassword: true,
  );

  DeleteAccountCubit buildOtpCubit() => DeleteAccountCubit(
    repository: repository,
    authCubit: authCubit,
    hasPassword: false,
  );

  group('DeleteAccountCubit', () {
    test('initial state is correct', () {
      final cubit = buildPasswordCubit();
      expect(cubit.state.status, DeleteAccountStatus.initial);
      expect(cubit.state.password, '');
      expect(cubit.state.otp, '');
      expect(cubit.state.obscurePassword, isTrue);
      expect(cubit.state.errorMessage, isNull);
      expect(cubit.state.purgeAt, isNull);
      expect(cubit.state.resendCooldownSeconds, 0);
      expect(cubit.hasPassword, isTrue);
    });

    group('passwordChanged', () {
      blocTest<DeleteAccountCubit, DeleteAccountState>(
        'updates password and clears errorMessage',
        build: buildPasswordCubit,
        seed: () => const DeleteAccountState(errorMessage: 'old error'),
        act: (c) => c.passwordChanged('secret'),
        expect: () => [
          isA<DeleteAccountState>()
              .having((s) => s.password, 'password', 'secret')
              .having((s) => s.errorMessage, 'errorMessage', isNull),
        ],
      );
    });

    group('otpChanged', () {
      blocTest<DeleteAccountCubit, DeleteAccountState>(
        'updates otp and clears errorMessage',
        build: buildOtpCubit,
        seed: () => const DeleteAccountState(errorMessage: 'old error'),
        act: (c) => c.otpChanged('123456'),
        expect: () => [
          isA<DeleteAccountState>()
              .having((s) => s.otp, 'otp', '123456')
              .having((s) => s.errorMessage, 'errorMessage', isNull),
        ],
      );
    });

    group('togglePasswordVisibility', () {
      blocTest<DeleteAccountCubit, DeleteAccountState>(
        'flips obscurePassword',
        build: buildPasswordCubit,
        act: (c) => c.togglePasswordVisibility(),
        expect: () => [
          isA<DeleteAccountState>().having(
            (s) => s.obscurePassword,
            'obscurePassword',
            isFalse,
          ),
        ],
      );
    });

    group('requestCode', () {
      blocTest<DeleteAccountCubit, DeleteAccountState>(
        'emits sendingCode → codeSent with 30-second cooldown on success',
        setUp: () {
          when(() => repository.requestDeletionCode()).thenAnswer((_) async {});
        },
        build: buildOtpCubit,
        act: (c) => c.requestCode(),
        expect: () => [
          isA<DeleteAccountState>().having(
            (s) => s.status,
            'status',
            DeleteAccountStatus.sendingCode,
          ),
          isA<DeleteAccountState>()
              .having((s) => s.status, 'status', DeleteAccountStatus.codeSent)
              .having((s) => s.resendCooldownSeconds, 'cooldown', 30),
        ],
      );

      blocTest<DeleteAccountCubit, DeleteAccountState>(
        'is a no-op when cooldown is active',
        build: buildOtpCubit,
        seed: () => const DeleteAccountState(resendCooldownSeconds: 15),
        act: (c) => c.requestCode(),
        expect: () => [],
        verify: (_) {
          verifyNever(() => repository.requestDeletionCode());
        },
      );

      blocTest<DeleteAccountCubit, DeleteAccountState>(
        'emits initial + errorMessage on ApiException',
        setUp: () {
          when(() => repository.requestDeletionCode()).thenThrow(
            const ApiException(code: 'SERVER_ERROR', message: 'Try again'),
          );
        },
        build: buildOtpCubit,
        act: (c) => c.requestCode(),
        expect: () => [
          isA<DeleteAccountState>().having(
            (s) => s.status,
            'status',
            DeleteAccountStatus.sendingCode,
          ),
          isA<DeleteAccountState>()
              .having((s) => s.status, 'status', DeleteAccountStatus.initial)
              .having((s) => s.errorMessage, 'errorMessage', 'Try again'),
        ],
      );
    });

    group('deleteAccount (password path)', () {
      final purgeDateTime = DateTime.parse(_purgeAt);

      blocTest<DeleteAccountCubit, DeleteAccountState>(
        'emits loading → success and calls logout',
        setUp: () {
          when(
            () => repository.deleteAccount(
              password: any(named: 'password'),
              code: any(named: 'code'),
            ),
          ).thenAnswer(
            (_) async => AccountDeleteResult(
              purgeAt: purgeDateTime,
              message: 'Account scheduled for deletion.',
            ),
          );
        },
        build: buildPasswordCubit,
        seed: () => const DeleteAccountState(password: 'secret123'),
        act: (c) => c.deleteAccount(),
        expect: () => [
          isA<DeleteAccountState>().having(
            (s) => s.status,
            'status',
            DeleteAccountStatus.loading,
          ),
          isA<DeleteAccountState>()
              .having((s) => s.status, 'status', DeleteAccountStatus.success)
              .having((s) => s.purgeAt, 'purgeAt', purgeDateTime),
        ],
        verify: (_) {
          verify(() => authCubit.logout()).called(1);
        },
      );

      blocTest<DeleteAccountCubit, DeleteAccountState>(
        'emits loading → failure on ApiException',
        setUp: () {
          when(
            () => repository.deleteAccount(
              password: any(named: 'password'),
              code: any(named: 'code'),
            ),
          ).thenThrow(
            const ApiException(
              code: 'WRONG_PASSWORD',
              message: 'Incorrect password.',
            ),
          );
        },
        build: buildPasswordCubit,
        seed: () => const DeleteAccountState(password: 'wrong'),
        act: (c) => c.deleteAccount(),
        expect: () => [
          isA<DeleteAccountState>().having(
            (s) => s.status,
            'status',
            DeleteAccountStatus.loading,
          ),
          isA<DeleteAccountState>()
              .having((s) => s.status, 'status', DeleteAccountStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Incorrect password.',
              ),
        ],
        verify: (_) {
          verifyNever(() => authCubit.logout());
        },
      );
    });

    group('deleteAccount (OTP path)', () {
      final purgeDateTime = DateTime.parse(_purgeAt);

      blocTest<DeleteAccountCubit, DeleteAccountState>(
        'emits loading → success and calls logout',
        setUp: () {
          when(
            () => repository.deleteAccount(
              password: any(named: 'password'),
              code: any(named: 'code'),
            ),
          ).thenAnswer(
            (_) async => AccountDeleteResult(
              purgeAt: purgeDateTime,
              message: 'Account scheduled for deletion.',
            ),
          );
        },
        build: buildOtpCubit,
        seed: () => const DeleteAccountState(otp: '123456'),
        act: (c) => c.deleteAccount(),
        expect: () => [
          isA<DeleteAccountState>().having(
            (s) => s.status,
            'status',
            DeleteAccountStatus.loading,
          ),
          isA<DeleteAccountState>()
              .having((s) => s.status, 'status', DeleteAccountStatus.success)
              .having((s) => s.purgeAt, 'purgeAt', purgeDateTime),
        ],
        verify: (_) {
          verify(() => authCubit.logout()).called(1);
        },
      );

      blocTest<DeleteAccountCubit, DeleteAccountState>(
        'maps RATE_LIMITED code to user-friendly message',
        setUp: () {
          when(
            () => repository.deleteAccount(
              password: any(named: 'password'),
              code: any(named: 'code'),
            ),
          ).thenThrow(
            const ApiException(
              code: 'RATE_LIMITED',
              message: 'rate limit exceeded',
            ),
          );
        },
        build: buildOtpCubit,
        seed: () => const DeleteAccountState(otp: '123456'),
        act: (c) => c.deleteAccount(),
        expect: () => [
          isA<DeleteAccountState>().having(
            (s) => s.status,
            'status',
            DeleteAccountStatus.loading,
          ),
          isA<DeleteAccountState>()
              .having((s) => s.status, 'status', DeleteAccountStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Too many attempts. Please try again later.',
              ),
        ],
      );

      blocTest<DeleteAccountCubit, DeleteAccountState>(
        'unknown error code surfaces the raw message',
        setUp: () {
          when(
            () => repository.deleteAccount(
              password: any(named: 'password'),
              code: any(named: 'code'),
            ),
          ).thenThrow(
            const ApiException(
              code: 'UNKNOWN',
              message: 'Something went wrong',
            ),
          );
        },
        build: buildOtpCubit,
        seed: () => const DeleteAccountState(otp: '123456'),
        act: (c) => c.deleteAccount(),
        expect: () => [
          isA<DeleteAccountState>().having(
            (s) => s.status,
            'status',
            DeleteAccountStatus.loading,
          ),
          isA<DeleteAccountState>()
              .having((s) => s.status, 'status', DeleteAccountStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Something went wrong',
              ),
        ],
      );
    });
  });
}
