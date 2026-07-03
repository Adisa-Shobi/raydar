import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/features/senders/cubit/my_submissions_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/my_submissions_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockTemplateSubmissionRepository repository;

  setUp(() {
    repository = MockTemplateSubmissionRepository();
  });

  MySubmissionsCubit buildCubit() =>
      MySubmissionsCubit(repository: repository, appEventBus: AppEventBus());

  group('MySubmissionsCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, MySubmissionsStatus.initial);
      expect(cubit.state.submissions, isEmpty);
    });

    blocTest<MySubmissionsCubit, MySubmissionsState>(
      'emits [loading, success] with submissions on load',
      setUp: () => when(() => repository.listMine()).thenAnswer(
        (_) async => [
          buildSubmission(),
          buildSubmission(id: 'sub-2', status: SubmissionStatus.approved),
        ],
      ),
      build: buildCubit,
      act: (cubit) => cubit.load(),
      expect: () => [
        isA<MySubmissionsState>().having(
          (s) => s.status,
          'status',
          MySubmissionsStatus.loading,
        ),
        isA<MySubmissionsState>()
            .having((s) => s.status, 'status', MySubmissionsStatus.success)
            .having((s) => s.submissions, 'submissions', hasLength(2)),
      ],
    );

    blocTest<MySubmissionsCubit, MySubmissionsState>(
      'emits [loading, failure] on error',
      setUp: () => when(
        () => repository.listMine(),
      ).thenThrow(const ApiException(code: 'x', message: 'network down')),
      build: buildCubit,
      act: (cubit) => cubit.load(),
      expect: () => [
        isA<MySubmissionsState>().having(
          (s) => s.status,
          'status',
          MySubmissionsStatus.loading,
        ),
        isA<MySubmissionsState>()
            .having((s) => s.status, 'status', MySubmissionsStatus.failure)
            .having((s) => s.errorMessage, 'errorMessage', 'network down'),
      ],
    );

    blocTest<MySubmissionsCubit, MySubmissionsState>(
      'refresh re-fetches the list',
      setUp: () => when(
        () => repository.listMine(),
      ).thenAnswer((_) async => [buildSubmission()]),
      build: buildCubit,
      act: (cubit) => cubit.refresh(),
      expect: () => [
        isA<MySubmissionsState>().having(
          (s) => s.status,
          'status',
          MySubmissionsStatus.loading,
        ),
        isA<MySubmissionsState>()
            .having((s) => s.status, 'status', MySubmissionsStatus.success)
            .having((s) => s.submissions, 'submissions', hasLength(1)),
      ],
      verify: (_) => verify(() => repository.listMine()).called(1),
    );
  });
}
