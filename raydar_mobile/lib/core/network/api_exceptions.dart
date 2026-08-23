import 'package:dio/dio.dart';

/// Backend error codes returned in `{"error": {"code": "..."}}`.
abstract final class BackendErrorCode {
  static const authenticationError = 'AUTHENTICATION_ERROR';
  static const accountPendingDeletion = 'ACCOUNT_PENDING_DELETION';
  static const otpInvalid = 'OTP_INVALID';
  static const rateLimited = 'RATE_LIMITED';
  static const conflict = 'CONFLICT';
}

class ApiException implements Exception {
  const ApiException({
    required this.code,
    required this.message,
    this.details = const [],
    this.retryAfter,
  });

  final String code;
  final String message;
  final List<String> details;

  /// Parsed from a 429's `Retry-After` header (seconds form only — the
  /// backend never sends the HTTP-date form).
  final Duration? retryAfter;

  factory ApiException.fromDioError(DioException error) {
    final response = error.response;

    if (error.type == DioExceptionType.connectionTimeout ||
        error.type == DioExceptionType.receiveTimeout ||
        error.type == DioExceptionType.sendTimeout ||
        error.type == DioExceptionType.connectionError) {
      return NetworkException(
        message: 'Unable to connect. Please check your internet connection.',
      );
    }

    if (response == null) {
      return NetworkException(message: error.message ?? 'Network error');
    }

    final data = response.data;
    String code = 'unknown';
    String message = 'Something went wrong';
    List<String> details = [];
    String? plusFeature;

    DateTime? purgeAt;

    if (data is Map<String, dynamic>) {
      final errorBody = data['error'];
      if (errorBody is Map<String, dynamic>) {
        code = errorBody['code'] as String? ?? code;
        message = errorBody['message'] as String? ?? message;
        final rawDetails = errorBody['details'];
        if (rawDetails is List) {
          details = rawDetails.map((e) => e.toString()).toList();
        } else if (rawDetails is Map<String, dynamic>) {
          plusFeature = rawDetails['feature'] as String?;
          purgeAt = DateTime.tryParse(rawDetails['purge_at'] as String? ?? '');
        }
      }
    }

    final statusCode = response.statusCode ?? 0;
    return switch (statusCode) {
      401 when code == BackendErrorCode.accountPendingDeletion =>
        AccountPendingDeletionException(
          message: message,
          purgeAt: purgeAt ?? DateTime.now().add(const Duration(days: 30)),
        ),
      401 => UnauthorizedException(
        message: message,
        code: code,
        details: details,
      ),
      402 => PlusRequiredException(message: message, feature: plusFeature),
      403 => ForbiddenException(message: message, details: details),
      404 => NotFoundException(message: message, details: details),
      422 => ValidationException(
        message: message,
        details: details,
        code: code,
      ),
      >= 500 => ServerException(message: message, details: details),
      429 => ApiException(
        code: code,
        message: message,
        details: details,
        retryAfter: _parseRetryAfter(response.headers.value('retry-after')),
      ),
      _ => ApiException(code: code, message: message, details: details),
    };
  }

  static Duration? _parseRetryAfter(String? header) {
    final seconds = int.tryParse(header ?? '');
    return seconds == null ? null : Duration(seconds: seconds);
  }

  @override
  String toString() => 'ApiException($code): $message';
}

class NetworkException extends ApiException {
  const NetworkException({required super.message})
    : super(code: 'network_error');
}

class UnauthorizedException extends ApiException {
  const UnauthorizedException({
    required super.message,
    super.code = BackendErrorCode.authenticationError,
    super.details,
  });
}

class ValidationException extends ApiException {
  const ValidationException({
    required super.message,
    super.details,
    super.code = 'validation_error',
  });
}

class ForbiddenException extends ApiException {
  const ForbiddenException({required super.message, super.details})
    : super(code: 'forbidden');
}

class NotFoundException extends ApiException {
  const NotFoundException({required super.message, super.details})
    : super(code: 'not_found');
}

class ServerException extends ApiException {
  const ServerException({required super.message, super.details})
    : super(code: 'server_error');
}

/// Thrown on 402 PLUS_REQUIRED. [feature] maps to details.feature (e.g. "insights").
class PlusRequiredException extends ApiException {
  const PlusRequiredException({required super.message, this.feature})
    : super(code: 'PLUS_REQUIRED');

  final String? feature;
}

/// Thrown on 401 ACCOUNT_PENDING_DELETION. [purgeAt] is when the hard-delete fires.
class AccountPendingDeletionException extends ApiException {
  const AccountPendingDeletionException({
    required super.message,
    required this.purgeAt,
  }) : super(code: 'ACCOUNT_PENDING_DELETION');

  final DateTime purgeAt;
}
