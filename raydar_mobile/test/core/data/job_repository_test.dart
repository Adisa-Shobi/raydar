import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/network/network.dart';

class _MockDioClient extends Mock implements DioClient {}

class _MockDio extends Mock implements Dio {}

void main() {
  late _MockDioClient dioClient;
  late _MockDio dio;
  late JobRepository repository;

  final requestOptions = RequestOptions(path: '/scan');

  setUp(() {
    dioClient = _MockDioClient();
    dio = _MockDio();
    when(() => dioClient.dio).thenReturn(dio);
    repository = JobRepository(dioClient: dioClient);
  });

  group('JobRepository.startScan', () {
    test('returns the job id parsed from the Location header', () async {
      when(() => dio.post(any(), data: any(named: 'data'))).thenAnswer(
        (_) async => Response(
          requestOptions: requestOptions,
          statusCode: 202,
          headers: Headers.fromMap({
            'location': ['/api/v1/job/job-123'],
          }),
        ),
      );

      expect(await repository.startScan(), 'job-123');
    });

    test('throws ApiException, not a raw Exception, when the Location '
        'header is missing', () async {
      when(() => dio.post(any(), data: any(named: 'data'))).thenAnswer(
        (_) async => Response(requestOptions: requestOptions, statusCode: 202),
      );

      await expectLater(
        () => repository.startScan(),
        throwsA(isA<ApiException>()),
      );
    });
  });
}
