import 'package:dio/dio.dart';

class ApiException implements Exception {
  const ApiException({
    required this.code,
    required this.message,
    this.details = const [],
  });

  final String code;
  final String message;
  final List<String> details;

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
        }
      }
    }

    final statusCode = response.statusCode ?? 0;
    return switch (statusCode) {
      401 => UnauthorizedException(message: message, details: details),
      402 => PlusRequiredException(message: message, feature: plusFeature),
      403 => ForbiddenException(message: message, details: details),
      404 => NotFoundException(message: message, details: details),
      422 => ValidationException(
        message: message,
        details: details,
        code: code,
      ),
      >= 500 => ServerException(message: message, details: details),
      _ => ApiException(code: code, message: message, details: details),
    };
  }

  @override
  String toString() => 'ApiException($code): $message';
}

class NetworkException extends ApiException {
  const NetworkException({required super.message})
    : super(code: 'network_error');
}

class UnauthorizedException extends ApiException {
  const UnauthorizedException({required super.message, super.details})
    : super(code: 'unauthorized');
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

/// Thrown when the server returns 402 PLUS_REQUIRED.
/// [feature] is the value of details.feature from the error body (e.g. "insights"),
/// which can be forwarded to showPlusPaywall as a contextLine.
class PlusRequiredException extends ApiException {
  const PlusRequiredException({required super.message, this.feature})
    : super(code: 'PLUS_REQUIRED');

  final String? feature;
}
