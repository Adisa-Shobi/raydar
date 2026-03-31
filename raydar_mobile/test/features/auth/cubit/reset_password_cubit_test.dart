import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/auth/cubit/reset_password_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/reset_password_state.dart';
import 'package:raydar_mobile/features/auth/models/password_strength.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockAuthRepository repository;

  setUp(() {
    repository = MockAuthRepository();
  });

  ResetPasswordCubit buildCubit() => ResetPasswordCubit(
    repository: repository,
    resetToken: 'scoped-jwt-token',
  );

  group('ResetPasswordCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, ResetPasswordStatus.initial);
      expect(cubit.state.password, '');
      expect(cubit.state.confirmPassword, '');
      expect(cubit.state.obscurePassword, isTrue);
      expect(cubit.state.obscureConfirmPassword, isTrue);
      expect(cubit.state.passwordStrength, PasswordStrength.none);
      expect(cubit.state.errorMessage, isNull);
    });

    group('passwordChanged', () {
      blocTest<ResetPasswordCubit, ResetPasswordState>(
        'updates password and calculates strength',
        build: buildCubit,
        act: (cubit) => cubit.passwordChanged('Str0ng!Pass'),
        expect: () => [
          isA<ResetPasswordState>()
              .having((s) => s.password, 'password', 'Str0ng!Pass')
              .having(
                (s) => s.passwordStrength,
                'passwordStrength',
                isNot(PasswordStrength.none),
              ),
        ],
      );

      blocTest<ResetPasswordCubit, ResetPasswordState>(
        'returns none for empty password',
        build: buildCubit,
        act: (cubit) => cubit.passwordChanged(''),
        expect: () => [
          isA<ResetPasswordState>().having(
            (s) => s.passwordStrength,
            'passwordStrength',
            PasswordStrength.none,
          ),
        ],
      );

      blocTest<ResetPasswordCubit, ResetPasswordState>(
        'resets failure status to initial',
        build: buildCubit,
        seed: () => const ResetPasswordState(
          status: ResetPasswordStatus.failure,
          errorMessage: 'some error',
        ),
        act: (cubit) => cubit.passwordChanged('newpass'),
        expect: () => [
          isA<ResetPasswordState>().having(
            (s) => s.status,
            'status',
            ResetPasswordStatus.initial,
          ),
        ],
      );
    });

    group('confirmPasswordChanged', () {
      blocTest<ResetPasswordCubit, ResetPasswordState>(
        'updates confirm password',
        build: buildCubit,
        act: (cubit) => cubit.confirmPasswordChanged('secret123'),
        expect: () => [
          isA<ResetPasswordState>().having(
            (s) => s.confirmPassword,
            'confirmPassword',
            'secret123',
          ),
        ],
      );

      blocTest<ResetPasswordCubit, ResetPasswordState>(
        'resets failure status to initial',
        build: buildCubit,
        seed: () => const ResetPasswordState(
          status: ResetPasswordStatus.failure,
          errorMessage: 'some error',
        ),
        act: (cubit) => cubit.confirmPasswordChanged('newpass'),
        expect: () => [
          isA<ResetPasswordState>().having(
            (s) => s.status,
            'status',
            ResetPasswordStatus.initial,
          ),
        ],
      );
    });

    group('togglePasswordVisibility', () {
      blocTest<ResetPasswordCubit, ResetPasswordState>(
        'flips obscurePassword',
        build: buildCubit,
        act: (cubit) => cubit.togglePasswordVisibility(),
        expect: () => [
          isA<ResetPasswordState>().having(
            (s) => s.obscurePassword,
            'obscurePassword',
            isFalse,
          ),
        ],
      );
    });

    group('toggleConfirmPasswordVisibility', () {
      blocTest<ResetPasswordCubit, ResetPasswordState>(
        'flips obscureConfirmPassword',
        build: buildCubit,
        act: (cubit) => cubit.toggleConfirmPasswordVisibility(),
        expect: () => [
          isA<ResetPasswordState>().having(
            (s) => s.obscureConfirmPassword,
            'obscureConfirmPassword',
            isFalse,
          ),
        ],
      );
    });

    group('resetPassword', () {
      blocTest<ResetPasswordCubit, ResetPasswordState>(
        'emits failure when password is empty',
        build: buildCubit,
        seed: () => const ResetPasswordState(confirmPassword: 'secret123'),
        act: (cubit) => cubit.resetPassword(),
        expect: () => [
          isA<ResetPasswordState>()
              .having((s) => s.status, 'status', ResetPasswordStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Password is required.',
              ),
        ],
      );

      blocTest<ResetPasswordCubit, ResetPasswordState>(
        'emits failure when password is too short',
        build: buildCubit,
        seed: () => const ResetPasswordState(
          password: 'short',
          confirmPassword: 'short',
        ),
        act: (cubit) => cubit.resetPassword(),
        expect: () => [
          isA<ResetPasswordState>()
              .having((s) => s.status, 'status', ResetPasswordStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Password must be at least 8 characters.',
              ),
        ],
      );

      blocTest<ResetPasswordCubit, ResetPasswordState>(
        'emits failure when passwords do not match',
        build: buildCubit,
        seed: () => const ResetPasswordState(
          password: 'secret123',
          confirmPassword: 'different',
        ),
        act: (cubit) => cubit.resetPassword(),
        expect: () => [
          isA<ResetPasswordState>()
              .having((s) => s.status, 'status', ResetPasswordStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Passwords do not match.',
              ),
        ],
      );

      blocTest<ResetPasswordCubit, ResetPasswordState>(
        'emits [loading, success] on valid reset',
        setUp: () {
          when(
            () => repository.resetPassword(
              resetToken: any(named: 'resetToken'),
              newPassword: any(named: 'newPassword'),
            ),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        seed: () => const ResetPasswordState(
          password: 'NewSecure123!',
          confirmPassword: 'NewSecure123!',
        ),
        act: (cubit) => cubit.resetPassword(),
        expect: () => [
          isA<ResetPasswordState>().having(
            (s) => s.status,
            'status',
            ResetPasswordStatus.loading,
          ),
          isA<ResetPasswordState>().having(
            (s) => s.status,
            'status',
            ResetPasswordStatus.success,
          ),
        ],
        verify: (_) {
          verify(
            () => repository.resetPassword(
              resetToken: 'scoped-jwt-token',
              newPassword: 'NewSecure123!',
            ),
          ).called(1);
        },
      );

      blocTest<ResetPasswordCubit, ResetPasswordState>(
        'emits [loading, failure] when API throws',
        setUp: () {
          when(
            () => repository.resetPassword(
              resetToken: any(named: 'resetToken'),
              newPassword: any(named: 'newPassword'),
            ),
          ).thenThrow(
            const ApiException(
              code: 'same_password',
              message: 'New password cannot be the same as current password',
            ),
          );
        },
        build: buildCubit,
        seed: () => const ResetPasswordState(
          password: 'OldPass123!',
          confirmPassword: 'OldPass123!',
        ),
        act: (cubit) => cubit.resetPassword(),
        expect: () => [
          isA<ResetPasswordState>().having(
            (s) => s.status,
            'status',
            ResetPasswordStatus.loading,
          ),
          isA<ResetPasswordState>()
              .having((s) => s.status, 'status', ResetPasswordStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'New password cannot be the same as current password',
              ),
        ],
      );
    });
  });
}
