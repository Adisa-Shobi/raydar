import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/features/auth/data/social_auth_service.dart';
import 'package:sign_in_with_apple/sign_in_with_apple.dart';

import '../../../helpers/mocks.dart';

class MockAuthorizationCredentialAppleID extends Mock
    implements AuthorizationCredentialAppleID {}

void main() {
  late MockGoogleSignIn mockGoogleSignIn;
  late MockGoogleSignInAccount mockGoogleSignInAccount;
  late MockAuthorizationCredentialAppleID mockAppleCredential;

  setUp(() {
    mockGoogleSignIn = MockGoogleSignIn();
    mockGoogleSignInAccount = MockGoogleSignInAccount();
    mockAppleCredential = MockAuthorizationCredentialAppleID();
  });

  group('SocialAuthService', () {
    group('Google Sign In', () {
      test('should return auth code when successful', () async {
        final service = SocialAuthService(googleSignIn: mockGoogleSignIn);

        when(() => mockGoogleSignIn.signOut()).thenAnswer((_) async => null);
        when(
          () => mockGoogleSignInAccount.serverAuthCode,
        ).thenReturn('google-auth-code');
        when(
          () => mockGoogleSignIn.signIn(),
        ).thenAnswer((_) async => mockGoogleSignInAccount);

        final result = await service.getAuthCode(SocialProvider.google);

        expect(result.authCode, 'google-auth-code');
        expect(result.idToken, isNull);
        verify(() => mockGoogleSignIn.signOut()).called(1);
        verify(() => mockGoogleSignIn.signIn()).called(1);
      });

      test(
        'should throw SocialAuthCanceledException when user cancels',
        () async {
          final service = SocialAuthService(googleSignIn: mockGoogleSignIn);

          when(() => mockGoogleSignIn.signOut()).thenAnswer((_) async => null);
          when(() => mockGoogleSignIn.signIn()).thenAnswer((_) async => null);

          expect(
            () => service.getAuthCode(SocialProvider.google),
            throwsA(isA<SocialAuthCanceledException>()),
          );
        },
      );

      test('should throw Exception when server auth code is missing', () async {
        final service = SocialAuthService(googleSignIn: mockGoogleSignIn);

        when(() => mockGoogleSignIn.signOut()).thenAnswer((_) async => null);
        when(() => mockGoogleSignInAccount.serverAuthCode).thenReturn(null);
        when(
          () => mockGoogleSignIn.signIn(),
        ).thenAnswer((_) async => mockGoogleSignInAccount);

        expect(
          () => service.getAuthCode(SocialProvider.google),
          throwsA(
            isA<Exception>().having(
              (e) => e.toString(),
              'message',
              contains('Missing server auth code'),
            ),
          ),
        );
      });
    });

    group('Apple Sign In', () {
      test('should return auth code when successful', () async {
        when(
          () => mockAppleCredential.authorizationCode,
        ).thenReturn('apple-auth-code');
        when(
          () => mockAppleCredential.identityToken,
        ).thenReturn('apple-id-token');

        final service = SocialAuthService(
          googleSignIn: mockGoogleSignIn,
          getAppleIDCredential:
              ({
                nonce,
                required scopes,
                state,
                webAuthenticationOptions,
              }) async {
                return mockAppleCredential;
              },
        );

        final result = await service.getAuthCode(SocialProvider.apple);

        expect(result.authCode, 'apple-auth-code');
        expect(result.idToken, 'apple-id-token');
      });

      test(
        'should throw SocialAuthCanceledException when user cancels',
        () async {
          final service = SocialAuthService(
            googleSignIn: mockGoogleSignIn,
            getAppleIDCredential:
                ({
                  nonce,
                  required scopes,
                  state,
                  webAuthenticationOptions,
                }) async {
                  throw SignInWithAppleAuthorizationException(
                    code: AuthorizationErrorCode.canceled,
                    message: 'Canceled',
                  );
                },
          );

          expect(
            () => service.getAuthCode(SocialProvider.apple),
            throwsA(isA<SocialAuthCanceledException>()),
          );
        },
      );

      test(
        'should rethrow other SignInWithAppleAuthorizationException',
        () async {
          final service = SocialAuthService(
            googleSignIn: mockGoogleSignIn,
            getAppleIDCredential:
                ({
                  nonce,
                  required scopes,
                  state,
                  webAuthenticationOptions,
                }) async {
                  throw SignInWithAppleAuthorizationException(
                    code: AuthorizationErrorCode.failed,
                    message: 'Failed',
                  );
                },
          );

          expect(
            () => service.getAuthCode(SocialProvider.apple),
            throwsA(isA<SignInWithAppleAuthorizationException>()),
          );
        },
      );
    });
  });
}
