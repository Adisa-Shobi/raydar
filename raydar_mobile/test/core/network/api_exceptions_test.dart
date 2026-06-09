import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/network/network.dart';

ApiException _mapStatus(int status) {
  final options = RequestOptions(path: '/x');
  return ApiException.fromDioError(
    DioException(
      requestOptions: options,
      type: DioExceptionType.badResponse,
      response: Response<dynamic>(
        requestOptions: options,
        statusCode: status,
        data: {
          'error': {'code': 'gone', 'message': 'nope'},
        },
      ),
    ),
  );
}

void main() {
  group('ApiException.fromDioError status mapping', () {
    test('404 maps to NotFoundException', () {
      expect(_mapStatus(404), isA<NotFoundException>());
    });

    test('401/403/500 keep their existing subclasses', () {
      expect(_mapStatus(401), isA<UnauthorizedException>());
      expect(_mapStatus(403), isA<ForbiddenException>());
      expect(_mapStatus(500), isA<ServerException>());
    });
  });
}
