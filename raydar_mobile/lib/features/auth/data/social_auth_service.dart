import 'package:google_sign_in/google_sign_in.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:sign_in_with_apple/sign_in_with_apple.dart';

class SocialAuthCanceledException implements Exception {}

class SocialAuthService {
  SocialAuthService({
    required GoogleSignIn googleSignIn,
    Future<AuthorizationCredentialAppleID> Function({
      required List<AppleIDAuthorizationScopes> scopes,
      String? nonce,
      String? state,
      WebAuthenticationOptions? webAuthenticationOptions,
    })?
    getAppleIDCredential,
  }) : _googleSignIn = googleSignIn,
       _getAppleIDCredential =
           getAppleIDCredential ?? SignInWithApple.getAppleIDCredential;

  final GoogleSignIn _googleSignIn;
  final Future<AuthorizationCredentialAppleID> Function({
    required List<AppleIDAuthorizationScopes> scopes,
    String? nonce,
    String? state,
    WebAuthenticationOptions? webAuthenticationOptions,
  })
  _getAppleIDCredential;

  Future<String> getAuthCode(SocialProvider provider) async {
    return switch (provider) {
      SocialProvider.google => _getGoogleAuthCode(),
      SocialProvider.apple => _getAppleAuthCode(),
    };
  }

  Future<String> _getGoogleAuthCode() async {
    // Best-effort cache clear so the picker is shown and a fresh
    // server auth code is generated instead of silently returning an old one.
    try {
      await _googleSignIn.signOut();
    } catch (_) {}

    final googleUser = await _googleSignIn.signIn();
    if (googleUser == null) {
      throw SocialAuthCanceledException();
    }

    final authCode = googleUser.serverAuthCode;
    if (authCode == null) {
      throw Exception(
        'Could not authenticate with Google. Missing server auth code.',
      );
    }

    return authCode;
  }

  Future<String> _getAppleAuthCode() async {
    try {
      final credential = await _getAppleIDCredential(
        scopes: [
          AppleIDAuthorizationScopes.email,
          AppleIDAuthorizationScopes.fullName,
        ],
      );
      return credential.authorizationCode;
    } on SignInWithAppleAuthorizationException catch (e) {
      if (e.code == AuthorizationErrorCode.canceled) {
        throw SocialAuthCanceledException();
      }
      rethrow;
    }
  }
}
