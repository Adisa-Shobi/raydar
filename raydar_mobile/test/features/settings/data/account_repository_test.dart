import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/api_exceptions.dart';
import 'package:raydar_mobile/core/network/api_interceptors.dart';
import 'package:raydar_mobile/features/settings/data/account_repository.dart';

class _MockDio extends Mock implements Dio {}

void main() {
  late _MockDio dio;
  late AccountRepository repository;

  final requestOptions = RequestOptions(path: '/user');

  setUp(() {
    dio = _MockDio();
    repository = AccountRepository(dio: dio);
    registerFallbackValue(AuthInterceptor.skipRetry());
  });

  group('AccountRepository.requestDeletionCode', () {
    test('completes on 200', () async {
      when(() => dio.post(any())).thenAnswer(
        (_) async => Response(requestOptions: requestOptions, statusCode: 200),
      );

      await expectLater(repository.requestDeletionCode(), completes);
    });

    test('wraps DioException as ApiException', () async {
      when(() => dio.post(any())).thenThrow(
        DioException(
          requestOptions: requestOptions,
          response: Response(
            requestOptions: requestOptions,
            statusCode: 429,
            data: const {
              'error': {'code': 'RATE_LIMITED', 'message': 'Too many requests'},
            },
          ),
        ),
      );

      await expectLater(
        () => repository.requestDeletionCode(),
        throwsA(isA<ApiException>()),
      );
    });
  });

  group('AccountRepository.deleteAccount', () {
    test('parses purge_at and message from 200 response', () async {
      when(
        () => dio.delete(
          any(),
          data: any(named: 'data'),
          options: any(named: 'options'),
        ),
      ).thenAnswer(
        (_) async => Response(
          requestOptions: requestOptions,
          statusCode: 200,
          data: {
            'purge_at': '2026-07-24T00:00:00.000Z',
            'message': 'Account scheduled for deletion.',
          },
        ),
      );

      final result = await repository.deleteAccount(password: 'secret');

      expect(result.purgeAt, DateTime.parse('2026-07-24T00:00:00.000Z'));
      expect(result.message, 'Account scheduled for deletion.');
    });

    test('password path: body contains only password key', () async {
      when(
        () => dio.delete(
          any(),
          data: any(named: 'data'),
          options: any(named: 'options'),
        ),
      ).thenAnswer(
        (_) async => Response(
          requestOptions: requestOptions,
          statusCode: 200,
          data: {'purge_at': '2026-07-24T00:00:00.000Z', 'message': ''},
        ),
      );

      await repository.deleteAccount(password: 'my-password');

      final captured = verify(
        () => dio.delete(
          any(),
          data: captureAny(named: 'data'),
          options: any(named: 'options'),
        ),
      ).captured;
      expect(captured.single, {'password': 'my-password'});
    });

    test('OTP path: body contains only code key', () async {
      when(
        () => dio.delete(
          any(),
          data: any(named: 'data'),
          options: any(named: 'options'),
        ),
      ).thenAnswer(
        (_) async => Response(
          requestOptions: requestOptions,
          statusCode: 200,
          data: {'purge_at': '2026-07-24T00:00:00.000Z', 'message': ''},
        ),
      );

      await repository.deleteAccount(code: '123456');

      final captured = verify(
        () => dio.delete(
          any(),
          data: captureAny(named: 'data'),
          options: any(named: 'options'),
        ),
      ).captured;
      expect(captured.single, {'code': '123456'});
    });

    test('wraps DioException as ApiException', () async {
      when(
        () => dio.delete(
          any(),
          data: any(named: 'data'),
          options: any(named: 'options'),
        ),
      ).thenThrow(
        DioException(
          requestOptions: requestOptions,
          response: Response(
            requestOptions: requestOptions,
            statusCode: 401,
            data: const {
              'error': {
                'code': 'WRONG_PASSWORD',
                'message': 'Incorrect password.',
              },
            },
          ),
        ),
      );

      await expectLater(
        () => repository.deleteAccount(password: 'wrong'),
        throwsA(isA<ApiException>()),
      );
    });
  });
}
