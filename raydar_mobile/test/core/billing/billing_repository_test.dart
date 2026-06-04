import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/billing/billing_repository.dart';
import 'package:raydar_mobile/core/network/api_exceptions.dart';

class _MockDio extends Mock implements Dio {}

void main() {
  late _MockDio dio;
  late BillingRepository repository;

  final requestOptions = RequestOptions(path: '/billing/entitlements');

  setUp(() {
    dio = _MockDio();
    repository = BillingRepository(dio: dio);
  });

  group('BillingRepository.fetchEntitlement', () {
    test('parses a 200 response into a PlusEntitlement', () async {
      when(() => dio.get(any())).thenAnswer(
        (_) async => Response(
          requestOptions: requestOptions,
          statusCode: 200,
          data: {
            'has_plus': true,
            'source': 'paid',
            'status': 'active',
            'expires_at': '2026-12-31T23:59:59Z',
            'will_renew': true,
            'region': 'US',
          },
        ),
      );

      final result = await repository.fetchEntitlement();

      expect(result.hasPlus, isTrue);
      expect(result.status, 'active');
      expect(result.region, 'US');
    });

    test('maps a DioException to an ApiException', () async {
      when(() => dio.get(any())).thenThrow(
        DioException(
          requestOptions: requestOptions,
          response: Response(
            requestOptions: requestOptions,
            statusCode: 500,
            data: const {
              'error': {'code': 'INTERNAL', 'message': 'boom'},
            },
          ),
        ),
      );

      expect(
        () => repository.fetchEntitlement(),
        throwsA(isA<ServerException>()),
      );
    });

    test(
      'maps an unexpected parse failure to a PARSE_ERROR ApiException',
      () async {
        when(() => dio.get(any())).thenAnswer(
          (_) async => Response(
            requestOptions: requestOptions,
            statusCode: 200,
            // Not a Map — triggers the cast failure / PARSE_ERROR path.
            data: 'unexpected',
          ),
        );

        await expectLater(
          () => repository.fetchEntitlement(),
          throwsA(
            isA<ApiException>().having((e) => e.code, 'code', 'PARSE_ERROR'),
          ),
        );
      },
    );
  });
}
