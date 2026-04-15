import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/auth/cubit/signup_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/signup_state.dart';
import 'package:raydar_mobile/features/auth/models/password_strength.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockAuthRepository repository;
  late MockAuthCubit authCubit;
  late MockGoogleSignIn googleSignIn;

  setUp(() {
    repository = MockAuthRepository();
    authCubit = MockAuthCubit();
    googleSignIn = MockGoogleSignIn();
    when(() => googleSignIn.signOut()).thenAnswer((_) async => null);
  });

  SignupCubit buildCubit() => SignupCubit(
    repository: repository,
    authCubit: authCubit,
    googleSignIn: googleSignIn,
  );

  group('SignupCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, SignupStatus.initial);
      expect(cubit.state.email, '');
      expect(cubit.state.password, '');
      expect(cubit.state.confirmPassword, '');
      expect(cubit.state.agreedToTerms, isFalse);
      expect(cubit.state.obscurePassword, isTrue);
      expect(cubit.state.obscureConfirmPassword, isTrue);
      expect(cubit.state.passwordStrength, PasswordStrength.none);
    });

    group('emailChanged', () {
      blocTest<SignupCubit, SignupState>(
        'updates email and resets status',
        build: buildCubit,
        act: (cubit) => cubit.emailChanged('user@test.com'),
        expect: () => [
          isA<SignupState>()
              .having((s) => s.email, 'email', 'user@test.com')
              .having((s) => s.status, 'status', SignupStatus.initial),
        ],
      );
    });

    group('passwordChanged', () {
      blocTest<SignupCubit, SignupState>(
        'updates password and calculates strength',
        build: buildCubit,
        act: (cubit) => cubit.passwordChanged('short'),
        expect: () => [
          isA<SignupState>()
              .having((s) => s.password, 'password', 'short')
              .having(
                (s) => s.passwordStrength,
                'strength',
                PasswordStrength.weak,
              ),
        ],
      );

      blocTest<SignupCubit, SignupState>(
        'returns none for empty password',
        build: buildCubit,
        act: (cubit) => cubit.passwordChanged(''),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.passwordStrength,
            'strength',
            PasswordStrength.none,
          ),
        ],
      );

      blocTest<SignupCubit, SignupState>(
        'returns strong for complex password',
        build: buildCubit,
        act: (cubit) => cubit.passwordChanged('MyStr0ngP@ss!'),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.passwordStrength,
            'strength',
            PasswordStrength.strong,
          ),
        ],
      );
    });

    group('confirmPasswordChanged', () {
      blocTest<SignupCubit, SignupState>(
        'updates confirm password',
        build: buildCubit,
        act: (cubit) => cubit.confirmPasswordChanged('password'),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.confirmPassword,
            'confirmPassword',
            'password',
          ),
        ],
      );
    });

    group('toggleTerms', () {
      blocTest<SignupCubit, SignupState>(
        'sets agreedToTerms',
        build: buildCubit,
        act: (cubit) => cubit.toggleTerms(true),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.agreedToTerms,
            'agreedToTerms',
            isTrue,
          ),
        ],
      );
    });

    group('togglePasswordVisibility', () {
      blocTest<SignupCubit, SignupState>(
        'flips obscurePassword',
        build: buildCubit,
        act: (cubit) => cubit.togglePasswordVisibility(),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.obscurePassword,
            'obscurePassword',
            isFalse,
          ),
        ],
      );
    });

    group('toggleConfirmPasswordVisibility', () {
      blocTest<SignupCubit, SignupState>(
        'flips obscureConfirmPassword',
        build: buildCubit,
        act: (cubit) => cubit.toggleConfirmPasswordVisibility(),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.obscureConfirmPassword,
            'obscureConfirmPassword',
            isFalse,
          ),
        ],
      );
    });

    group('signup', () {
      blocTest<SignupCubit, SignupState>(
        'emits failure when email is empty',
        build: buildCubit,
        seed: () => const SignupState(
          password: 'password123',
          confirmPassword: 'password123',
          agreedToTerms: true,
        ),
        act: (cubit) => cubit.signup(),
        expect: () => [
          isA<SignupState>()
              .having((s) => s.status, 'status', SignupStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Email is required.',
              ),
        ],
      );

      blocTest<SignupCubit, SignupState>(
        'emits failure when email is invalid',
        build: buildCubit,
        seed: () => const SignupState(
          email: 'bad-email',
          password: 'password123',
          confirmPassword: 'password123',
          agreedToTerms: true,
        ),
        act: (cubit) => cubit.signup(),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.errorMessage,
            'errorMessage',
            'Enter a valid email address.',
          ),
        ],
      );

      blocTest<SignupCubit, SignupState>(
        'emits failure when password is too short',
        build: buildCubit,
        seed: () => const SignupState(
          email: 'test@example.com',
          password: 'short',
          confirmPassword: 'short',
          agreedToTerms: true,
        ),
        act: (cubit) => cubit.signup(),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.errorMessage,
            'errorMessage',
            'Password must be at least 8 characters.',
          ),
        ],
      );

      blocTest<SignupCubit, SignupState>(
        'emits failure when passwords do not match',
        build: buildCubit,
        seed: () => const SignupState(
          email: 'test@example.com',
          password: 'password123',
          confirmPassword: 'different123',
          agreedToTerms: true,
        ),
        act: (cubit) => cubit.signup(),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.errorMessage,
            'errorMessage',
            'Passwords do not match.',
          ),
        ],
      );

      blocTest<SignupCubit, SignupState>(
        'emits failure when terms not agreed',
        build: buildCubit,
        seed: () => const SignupState(
          email: 'test@example.com',
          password: 'password123',
          confirmPassword: 'password123',
        ),
        act: (cubit) => cubit.signup(),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.errorMessage,
            'errorMessage',
            'You must agree to the Terms of Service.',
          ),
        ],
      );

      blocTest<SignupCubit, SignupState>(
        'emits [loading, success] on valid signup',
        setUp: () {
          when(
            () => repository.signup(
              email: any(named: 'email'),
              password: any(named: 'password'),
            ),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        seed: () => const SignupState(
          email: 'test@example.com',
          password: 'password123',
          confirmPassword: 'password123',
          agreedToTerms: true,
        ),
        act: (cubit) => cubit.signup(),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.status,
            'status',
            SignupStatus.loading,
          ),
          isA<SignupState>().having(
            (s) => s.status,
            'status',
            SignupStatus.success,
          ),
        ],
      );

      blocTest<SignupCubit, SignupState>(
        'emits [loading, failure] when API throws',
        setUp: () {
          when(
            () => repository.signup(
              email: any(named: 'email'),
              password: any(named: 'password'),
            ),
          ).thenThrow(
            const ApiException(
              code: '409',
              message: 'Email already registered',
            ),
          );
        },
        build: buildCubit,
        seed: () => const SignupState(
          email: 'test@example.com',
          password: 'password123',
          confirmPassword: 'password123',
          agreedToTerms: true,
        ),
        act: (cubit) => cubit.signup(),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.status,
            'status',
            SignupStatus.loading,
          ),
          isA<SignupState>()
              .having((s) => s.status, 'status', SignupStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Email already registered',
              ),
        ],
      );
    });

    group('signupWithGoogle', () {
      blocTest<SignupCubit, SignupState>(
        'emits failure when terms not agreed',
        build: buildCubit,
        act: (cubit) => cubit.signupWithGoogle(),
        expect: () => [
          isA<SignupState>()
              .having((s) => s.status, 'status', SignupStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Kindly agree to Terms and Services.',
              ),
        ],
      );

      blocTest<SignupCubit, SignupState>(
        'emits [loading, initial] when user cancels',
        setUp: () {
          when(() => googleSignIn.signIn()).thenAnswer((_) async => null);
        },
        build: buildCubit,
        seed: () => const SignupState(agreedToTerms: true),
        act: (cubit) => cubit.signupWithGoogle(),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.status,
            'status',
            SignupStatus.loading,
          ),
          isA<SignupState>().having(
            (s) => s.status,
            'status',
            SignupStatus.initial,
          ),
        ],
      );

      blocTest<SignupCubit, SignupState>(
        'emits [loading, failure] when no auth code',
        setUp: () {
          final account = MockGoogleSignInAccount();
          when(() => account.serverAuthCode).thenReturn(null);
          when(() => googleSignIn.signIn()).thenAnswer((_) async => account);
        },
        build: buildCubit,
        seed: () => const SignupState(agreedToTerms: true),
        act: (cubit) => cubit.signupWithGoogle(),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.status,
            'status',
            SignupStatus.loading,
          ),
          isA<SignupState>()
              .having((s) => s.status, 'status', SignupStatus.failure)
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Could not authenticate with Google.',
              ),
        ],
      );

      blocTest<SignupCubit, SignupState>(
        'emits [loading, success] on valid Google flow',
        setUp: () {
          final account = MockGoogleSignInAccount();
          when(() => account.serverAuthCode).thenReturn('auth-code-123');
          when(() => googleSignIn.signIn()).thenAnswer((_) async => account);
          when(
            () => repository.socialLogin(
              provider: any(named: 'provider'),
              code: any(named: 'code'),
            ),
          ).thenAnswer((_) async => testUser);
        },
        build: buildCubit,
        seed: () => const SignupState(agreedToTerms: true),
        act: (cubit) => cubit.signupWithGoogle(),
        expect: () => [
          isA<SignupState>().having(
            (s) => s.status,
            'status',
            SignupStatus.loading,
          ),
          isA<SignupState>().having(
            (s) => s.status,
            'status',
            SignupStatus.success,
          ),
        ],
        verify: (_) {
          verify(() => authCubit.onAuthenticated(testUser)).called(1);
        },
      );
    });
  });
}
