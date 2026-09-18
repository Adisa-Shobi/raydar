import 'dart:async';

import 'package:dio/dio.dart';
import 'package:raydar_mobile/core/native/native_config.dart';
import 'package:raydar_mobile/core/network/api_endpoints.dart';
import 'package:raydar_mobile/core/network/api_exceptions.dart';
import 'package:raydar_mobile/core/storage/storage.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';

class AuthInterceptor extends Interceptor {
  AuthInterceptor({
    required SecureStorageService storage,
    required Dio dio,
    required VoidCallback onForceLogout,
  }) : _storage = storage,
       _dio = dio,
       _onForceLogout = onForceLogout;

  final SecureStorageService _storage;
  final Dio _dio;
  final VoidCallback _onForceLogout;

  Completer<bool>? _refreshCompleter;

  static const _skipRetryKey = 'skipAuthRetry';

  /// Marks a request so the interceptor won't refresh-and-retry on 401.
  /// Use for endpoints where 401 means "wrong credentials", not "expired token".
  static Options skipRetry([Options? base]) => (base ?? Options()).copyWith(
    extra: {...?base?.extra, _skipRetryKey: true},
  );

  static const _publicPaths = [
    ApiEndpoints.login,
    ApiEndpoints.signup,
    ApiEndpoints.refreshToken,
    ApiEndpoints.socialLogin,
    ApiEndpoints.reactivate,
  ];

  @override
  void onRequest(
    RequestOptions options,
    RequestInterceptorHandler handler,
  ) async {
    final path = options.path;
    final isPublic = _publicPaths.any((p) => path.contains(p));

    if (!isPublic) {
      final token = await _storage.getAccessToken();
      if (token != null) {
        options.headers['Authorization'] = 'Bearer $token';
      }
    }

    handler.next(options);
  }

  @override
  void onError(DioException err, ErrorInterceptorHandler handler) async {
    if (err.response?.statusCode != 401) {
      return handler.next(err);
    }

    // Callers can opt out of the refresh-and-retry loop (e.g. password
    // verification endpoints where 401 means "wrong credentials").
    if (err.requestOptions.extra[_skipRetryKey] == true) {
      return handler.reject(err);
    }

    // Only refresh + retry for real token failures. Application-level 401s
    // (OTP_INVALID, etc.) must pass through so callers surface the right error.
    final parsed = ApiException.fromDioError(err);
    if (parsed is! UnauthorizedException ||
        parsed.code != BackendErrorCode.authenticationError) {
      return handler.reject(err);
    }

    final path = err.requestOptions.path;
    final isPublic = _publicPaths.any((p) => path.contains(p));
    if (isPublic) {
      if (path.contains(ApiEndpoints.refreshToken)) {
        await _forceLogout();
      }
      return handler.reject(err);
    }

    // If a refresh is already in progress, wait for it
    if (_refreshCompleter != null) {
      final success = await _refreshCompleter!.future;
      if (success) {
        return handler.resolve(await _retryRequest(err.requestOptions));
      }
      return handler.reject(err);
    }

    _refreshCompleter = Completer<bool>();

    try {
      final refreshToken = await _storage.getRefreshToken();
      if (refreshToken == null) {
        _refreshCompleter!.complete(false);
        _refreshCompleter = null;
        await _forceLogout();
        return handler.reject(err);
      }

      // Use a separate plain Dio to avoid interceptor loop
      final refreshDio = Dio(
        BaseOptions(
          baseUrl: ApiEndpoints.baseUrl,
          contentType: 'application/json',
        ),
      );

      final response = await refreshDio.post(
        ApiEndpoints.refreshToken,
        data: {'refresh_token': refreshToken},
      );

      final newAccessToken = response.data['access_token'] as String;
      final newRefreshToken = response.data['refresh_token'] as String;
      await _storage.saveTokens(
        accessToken: newAccessToken,
        refreshToken: newRefreshToken,
      );

      _refreshCompleter!.complete(true);
      _refreshCompleter = null;

      return handler.resolve(await _retryRequest(err.requestOptions));
    } catch (e) {
      AppLogger.error('Token refresh failed', e);
      _refreshCompleter!.complete(false);
      _refreshCompleter = null;
      await _forceLogout();
      return handler.reject(err);
    }
  }

  /// Queued spends carry no user identity, so they must not outlive the session.
  Future<void> _forceLogout() async {
    await _storage.clearTokens();
    await clearNativeUserState();
    _onForceLogout();
  }

  Future<Response<dynamic>> _retryRequest(RequestOptions options) async {
    final token = await _storage.getAccessToken();
    options.headers['Authorization'] = 'Bearer $token';
    return _dio.fetch(options);
  }
}

typedef VoidCallback = void Function();
