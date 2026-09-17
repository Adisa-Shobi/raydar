import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/native/native_config.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/storage/storage.dart';
import 'package:raydar_mobile/features/auth/models/auth_response.dart';

class AuthRepository {
  AuthRepository({required Dio dio, required SecureStorageService storage})
    : _dio = dio,
      _storage = storage;

  final Dio _dio;
  final SecureStorageService _storage;

  Future<void> signup({
    required String name,
    required String email,
    required String password,
  }) async {
    try {
      await _dio.post(
        ApiEndpoints.signup,
        data: {'name': name, 'email': email, 'password': password},
      );
      // No tokens — email verification required first
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> verifyEmail({
    required String email,
    required String code,
  }) async {
    try {
      await _dio.post(
        ApiEndpoints.verifyEmail,
        data: {'email': email, 'code': code},
      );
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> resendVerification({required String email}) async {
    try {
      await _dio.post(ApiEndpoints.resendVerification, data: {'email': email});
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> requestPasswordReset({required String email}) async {
    try {
      await _dio.post(ApiEndpoints.forgotPassword, data: {'email': email});
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<String> verifyResetPin({
    required String email,
    required String code,
  }) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.verifyResetPin,
        data: {'email': email, 'code': code},
      );
      final token = response.data['reset_token'] as String?;
      if (token == null) {
        throw const ApiException(
          code: 'missing_token',
          message: 'Something went wrong. Please try again.',
        );
      }
      return token;
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> resetPassword({
    required String resetToken,
    required String newPassword,
  }) async {
    try {
      await _dio.post(
        ApiEndpoints.resetPassword,
        data: {'new_password': newPassword},
        options: Options(headers: {'Authorization': 'Bearer $resetToken'}),
      );
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<User> login({required String email, required String password}) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.login,
        data: {'email': email, 'password': password},
      );
      return await _saveAuthResponse(response.data);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<User> socialLogin({
    required String provider,
    required String code,
    String? idToken,
    String? name,
    bool reactivate = false,
  }) async {
    try {
      final data = {
        'provider': provider,
        'code': code,
        'reactivate': reactivate,
      };
      if (name != null) {
        data['name'] = name;
      }
      if (idToken != null) {
        data['id_token'] = idToken;
      }
      final response = await _dio.post(ApiEndpoints.socialLogin, data: data);
      return await _saveAuthResponse(response.data);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<User> reactivate({
    required String email,
    required String password,
  }) async {
    try {
      final response = await _dio.post(
        ApiEndpoints.reactivate,
        data: {'email': email, 'password': password},
      );
      return await _saveAuthResponse(response.data);
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<void> logout() async {
    try {
      await _dio.post(ApiEndpoints.logout);
    } on DioException catch (_) {
      // Best-effort — clear local state regardless
    } finally {
      await _storage.clearAll();
      await clearNativeUserState();
    }
  }

  Future<void> refreshTokens() async {
    try {
      final refreshToken = await _storage.getRefreshToken();
      if (refreshToken == null) {
        throw const UnauthorizedException(message: 'No refresh token');
      }

      final response = await _dio.post(
        ApiEndpoints.refreshToken,
        data: {'refresh_token': refreshToken},
      );

      await _storage.saveTokens(
        accessToken: response.data['access_token'] as String,
        refreshToken: response.data['refresh_token'] as String,
      );
    } on DioException catch (e) {
      throw ApiException.fromDioError(e);
    }
  }

  Future<bool> hasExistingSession() => _storage.hasValidSession();

  Future<String?> getUserEmail() => _storage.getUserEmail();

  Future<User?> getStoredUser() async {
    final id = await _storage.getUserId();
    final name = await _storage.getUserName();
    final email = await _storage.getUserEmail();
    final provider = await _storage.getUserProvider();
    final emailVerified = await _storage.getEmailVerified();
    final onboardingComplete = await _storage.getOnboardingComplete();
    final hasPassword = await _storage.getHasPassword();
    final notificationTopic = await _storage.getNotificationTopic();
    final createdAtRaw = await _storage.getUserCreatedAt();

    if (id == null ||
        email == null ||
        provider == null ||
        notificationTopic == null) {
      return null;
    }

    return User(
      id: id,
      name: name,
      email: email,
      provider: provider,
      emailVerified: emailVerified,
      onboardingComplete: onboardingComplete,
      hasPassword: hasPassword,
      notificationTopic: notificationTopic,
      createdAt: DateTime.tryParse(createdAtRaw ?? ''),
    );
  }

  Future<void> setOnboardingComplete() async {
    await _storage.setOnboardingComplete();
    try {
      await _dio.post(ApiEndpoints.onboardingComplete);
    } on DioException catch (_) {}
  }

  Future<User> _saveAuthResponse(Map<String, dynamic> data) async {
    final authResponse = AuthResponse.fromJson(data);
    final token = authResponse.token;
    final user = authResponse.user;

    await _storage.saveTokens(
      accessToken: token.accessToken,
      refreshToken: token.refreshToken,
    );

    await _storage.saveUserInfo(
      userId: user.id,
      name: user.name,
      email: user.email,
      provider: user.provider,
      emailVerified: user.emailVerified,
      onboardingComplete: user.onboardingComplete,
      hasPassword: user.hasPassword,
      notificationTopic: user.notificationTopic,
      createdAt: user.createdAt?.toIso8601String(),
    );

    return user;
  }
}
