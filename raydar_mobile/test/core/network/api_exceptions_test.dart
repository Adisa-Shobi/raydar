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

ApiException _mapPendingDeletion({String? purgeAt}) {
  final options = RequestOptions(path: '/auth/login');
  return ApiException.fromDioError(
    DioException(
      requestOptions: options,
      type: DioExceptionType.badResponse,
      response: Response<dynamic>(
        requestOptions: options,
        statusCode: 401,
        data: {
          'error': {
            'code': 'ACCOUNT_PENDING_DELETION',
            'message': 'Account is scheduled for deletion.',
            if (purgeAt != null)
              'details': {'purge_at': purgeAt}
            else
              'details': <String, dynamic>{},
          },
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

  group('AccountPendingDeletionException', () {
    test(
      '401 with ACCOUNT_PENDING_DELETION code maps to AccountPendingDeletionException',
      () {
        final ex = _mapPendingDeletion(purgeAt: '2026-07-24T00:00:00.000Z');
        expect(ex, isA<AccountPendingDeletionException>());
      },
    );

    test('purgeAt is parsed from details.purge_at', () {
      final ex =
          _mapPendingDeletion(purgeAt: '2026-07-24T00:00:00.000Z')
              as AccountPendingDeletionException;
      expect(ex.purgeAt, DateTime.parse('2026-07-24T00:00:00.000Z'));
    });

    test('purgeAt falls back to now+30d when purge_at is absent', () {
      final before = DateTime.now().add(const Duration(days: 30));
      final ex = _mapPendingDeletion() as AccountPendingDeletionException;
      final after = DateTime.now().add(const Duration(days: 30));
      expect(
        ex.purgeAt.isAfter(before.subtract(const Duration(seconds: 1))),
        isTrue,
      );
      expect(
        ex.purgeAt.isBefore(after.add(const Duration(seconds: 1))),
        isTrue,
      );
    });

    test(
      'plain 401 (no ACCOUNT_PENDING_DELETION code) maps to UnauthorizedException',
      () {
        expect(_mapStatus(401), isA<UnauthorizedException>());
        expect(_mapStatus(401), isNot(isA<AccountPendingDeletionException>()));
      },
    );
  });
}
