import 'dart:async';
import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/senders/cubit/template_library_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/template_library_state.dart';
import 'package:raydar_mobile/core/events/app_event.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockSenderRepository repository;
  late MockJobRepository jobRepository;
  late MockAppEventBus appEventBus;

  setUp(() {
    repository = MockSenderRepository();
    jobRepository = MockJobRepository();
    appEventBus = MockAppEventBus();
  });

  /// Builds cubit with stubs for _init(). The constructor calls _init()
  /// which fetches regions + templates asynchronously.
  TemplateLibraryCubit buildCubit({JobPoller? jobPoller}) {
    when(() => repository.fetchRegions()).thenAnswer((_) async => testRegions);
    when(
      () => repository.fetchTemplates(region: any(named: 'region')),
    ).thenAnswer((_) async => testTemplates);
    when(
      () => repository.fetchTemplates(),
    ).thenAnswer((_) async => testTemplates);
    when(
      () => jobRepository.startScan(
        lookbackDays: any(named: 'lookbackDays'),
        senderIds: any(named: 'senderIds'),
      ),
    ).thenAnswer((_) async => 'job-123');
    when(() => jobRepository.getJobStatus('job-123')).thenAnswer(
      (_) async => JobStatus(
        jobId: 'job-123',
        type: 'scan',
        userId: 'user',
        status: 'completed',
        progress: 100,
      ),
    );
    return TemplateLibraryCubit(
      repository: repository,
      jobRepository: jobRepository,
      appEventBus: appEventBus,
      jobPoller: jobPoller ?? JobPoller(repository: jobRepository),
    );
  }

  /// Delays act so _init() completes first, preventing race conditions.
  Future<void> Function(TemplateLibraryCubit) actAfterInit(
    void Function(TemplateLibraryCubit) action,
  ) {
    return (cubit) async {
      await Future.delayed(const Duration(milliseconds: 50));
      action(cubit);
    };
  }

  group('TemplateLibraryCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, TemplateLibraryStatus.initial);
      expect(cubit.state.selectedTemplateIds, isEmpty);
      expect(cubit.state.searchQuery, '');
    });

    group('_init', () {
      blocTest<TemplateLibraryCubit, TemplateLibraryState>(
        'loads regions and templates on construction',
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<TemplateLibraryState>()
              .having((s) => s.regions.length, 'regions.length', 3)
              .having((s) => s.templates.length, 'templates.length', 3)
              .having(
                (s) => s.isLoadingTemplates,
                'isLoadingTemplates',
                isFalse,
              ),
        ],
      );

      blocTest<TemplateLibraryCubit, TemplateLibraryState>(
        'emits errorMessage and stops loading on API error',
        setUp: () {
          when(() => repository.fetchRegions()).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Server error'),
          );
          when(() => repository.fetchTemplates()).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Server error'),
          );
        },
        build: () => TemplateLibraryCubit(
          repository: repository,
          jobRepository: jobRepository,
          appEventBus: appEventBus,
          jobPoller: JobPoller(repository: jobRepository),
        ),
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<TemplateLibraryState>()
              .having(
                (s) => s.isLoadingTemplates,
                'isLoadingTemplates',
                isFalse,
              )
              .having((s) => s.errorMessage, 'errorMessage', 'Server error'),
        ],
      );
    });

    group('selectRegion', () {
      blocTest<TemplateLibraryCubit, TemplateLibraryState>(
        'sets region and reloads templates',
        build: () {
          when(
            () => repository.fetchRegions(),
          ).thenAnswer((_) async => testRegions);
          when(
            () => repository.fetchTemplates(),
          ).thenAnswer((_) async => testTemplates);
          when(
            () => repository.fetchTemplates(region: any(named: 'region')),
          ).thenAnswer((_) async => testTemplates);
          when(
            () => repository.fetchTemplates(region: 'us'),
          ).thenAnswer((_) async => [testTemplates.first]);
          return TemplateLibraryCubit(
            repository: repository,
            jobRepository: jobRepository,
            appEventBus: appEventBus,
            jobPoller: JobPoller(repository: jobRepository),
          );
        },
        act: actAfterInit((cubit) => cubit.selectRegion('us')),
        wait: const Duration(milliseconds: 200),
        skip: 1, // skip _init emission
        expect: () => [
          isA<TemplateLibraryState>()
              .having((s) => s.selectedRegion, 'selectedRegion', 'us')
              .having(
                (s) => s.isLoadingTemplates,
                'isLoadingTemplates',
                isTrue,
              ),
          isA<TemplateLibraryState>()
              .having((s) => s.templates.length, 'templates.length', 1)
              .having(
                (s) => s.isLoadingTemplates,
                'isLoadingTemplates',
                isFalse,
              ),
        ],
      );
    });

    group('clearRegion', () {
      blocTest<TemplateLibraryCubit, TemplateLibraryState>(
        'clears region and reloads all templates',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.clearRegion()),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<TemplateLibraryState>()
              .having((s) => s.selectedRegion, 'selectedRegion', isNull)
              .having(
                (s) => s.isLoadingTemplates,
                'isLoadingTemplates',
                isTrue,
              ),
          isA<TemplateLibraryState>().having(
            (s) => s.isLoadingTemplates,
            'isLoadingTemplates',
            isFalse,
          ),
        ],
      );
    });

    group('toggleTemplate', () {
      blocTest<TemplateLibraryCubit, TemplateLibraryState>(
        'adds template id to selection',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.toggleTemplate('tmpl-1')),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<TemplateLibraryState>().having(
            (s) => s.selectedTemplateIds,
            'selectedTemplateIds',
            {'tmpl-1'},
          ),
        ],
      );

      blocTest<TemplateLibraryCubit, TemplateLibraryState>(
        'removes template id from selection when already selected',
        build: buildCubit,
        act: actAfterInit((cubit) {
          cubit.toggleTemplate('tmpl-1');
          cubit.toggleTemplate('tmpl-1');
        }),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<TemplateLibraryState>().having(
            (s) => s.selectedTemplateIds,
            'selectedTemplateIds',
            {'tmpl-1'},
          ),
          isA<TemplateLibraryState>().having(
            (s) => s.selectedTemplateIds,
            'selectedTemplateIds',
            isEmpty,
          ),
        ],
      );
    });

    group('updateSearchQuery', () {
      blocTest<TemplateLibraryCubit, TemplateLibraryState>(
        'updates search query',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.updateSearchQuery('chase')),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<TemplateLibraryState>().having(
            (s) => s.searchQuery,
            'searchQuery',
            'chase',
          ),
        ],
      );
    });

    group('filteredTemplates', () {
      test('returns all templates when query is empty', () {
        final state = TemplateLibraryState(templates: testTemplates);
        expect(state.filteredTemplates.length, 3);
      });

      test('filters templates by provider name case-insensitively', () {
        final state = TemplateLibraryState(
          templates: testTemplates,
          searchQuery: 'chase',
        );
        expect(state.filteredTemplates.length, 1);
        expect(state.filteredTemplates.first.providerName, 'Chase Bank');
      });

      test('returns empty list when no match', () {
        final state = TemplateLibraryState(
          templates: testTemplates,
          searchQuery: 'nonexistent',
        );
        expect(state.filteredTemplates, isEmpty);
      });
    });

    group('importSelected', () {
      blocTest<TemplateLibraryCubit, TemplateLibraryState>(
        'does nothing when no templates selected',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.importSelected()),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [],
      );

      blocTest<TemplateLibraryCubit, TemplateLibraryState>(
        'emits [importing, success] on successful import',
        setUp: () {
          when(
            () => repository.importFromTemplates(
              templateIds: any(named: 'templateIds'),
              emailProvider: any(named: 'emailProvider'),
            ),
          ).thenAnswer((_) async => [testSender]);
        },
        build: buildCubit,
        seed: () => TemplateLibraryState(
          templates: testTemplates,
          selectedTemplateIds: const {'tmpl-1'},
          isLoadingTemplates: false,
        ),
        act: actAfterInit((cubit) => cubit.importSelected()),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<TemplateLibraryState>().having(
            (s) => s.status,
            'status',
            TemplateLibraryStatus.importing,
          ),
          isA<TemplateLibraryState>().having(
            (s) => s.status,
            'status',
            TemplateLibraryStatus.scanning,
          ),
          isA<TemplateLibraryState>().having(
            (s) => s.status,
            'status',
            TemplateLibraryStatus.success,
          ),
        ],
        verify: (_) {
          verify(
            () => appEventBus.emit(const DataRefreshRequestedEvent()),
          ).called(1);
        },
      );

      blocTest<TemplateLibraryCubit, TemplateLibraryState>(
        'emits [importing, failure] on API error',
        setUp: () {
          when(
            () => repository.importFromTemplates(
              templateIds: any(named: 'templateIds'),
              emailProvider: any(named: 'emailProvider'),
            ),
          ).thenThrow(
            const ApiException(code: '400', message: 'Import failed'),
          );
        },
        build: buildCubit,
        seed: () => TemplateLibraryState(
          templates: testTemplates,
          selectedTemplateIds: const {'tmpl-1'},
          isLoadingTemplates: false,
        ),
        act: actAfterInit((cubit) => cubit.importSelected()),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<TemplateLibraryState>().having(
            (s) => s.status,
            'status',
            TemplateLibraryStatus.importing,
          ),
          isA<TemplateLibraryState>()
              .having((s) => s.status, 'status', TemplateLibraryStatus.failure)
              .having((s) => s.errorMessage, 'errorMessage', 'Import failed'),
        ],
      );

      blocTest<TemplateLibraryCubit, TemplateLibraryState>(
        'emits [importing, scanning, scanFailed] when the scan job fails',
        setUp: () {
          when(
            () => repository.fetchRegions(),
          ).thenAnswer((_) async => testRegions);
          when(
            () => repository.fetchTemplates(region: any(named: 'region')),
          ).thenAnswer((_) async => testTemplates);
          when(
            () => repository.fetchTemplates(),
          ).thenAnswer((_) async => testTemplates);
          when(
            () => repository.importFromTemplates(
              templateIds: any(named: 'templateIds'),
              emailProvider: any(named: 'emailProvider'),
            ),
          ).thenAnswer((_) async => [testSender]);
          when(
            () => jobRepository.startScan(
              lookbackDays: any(named: 'lookbackDays'),
              senderIds: any(named: 'senderIds'),
            ),
          ).thenAnswer((_) async => 'job-123');
          when(() => jobRepository.getJobStatus('job-123')).thenAnswer(
            (_) async => JobStatus(
              jobId: 'job-123',
              type: 'scan',
              userId: 'user',
              status: 'failed',
              progress: 0,
              error: 'Inbox scan failed',
            ),
          );
        },
        build: () => TemplateLibraryCubit(
          repository: repository,
          jobRepository: jobRepository,
          appEventBus: appEventBus,
          jobPoller: JobPoller(repository: jobRepository),
        ),
        seed: () => TemplateLibraryState(
          templates: testTemplates,
          selectedTemplateIds: const {'tmpl-1'},
          isLoadingTemplates: false,
        ),
        act: actAfterInit((cubit) => cubit.importSelected()),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<TemplateLibraryState>().having(
            (s) => s.status,
            'status',
            TemplateLibraryStatus.importing,
          ),
          isA<TemplateLibraryState>().having(
            (s) => s.status,
            'status',
            TemplateLibraryStatus.scanning,
          ),
          isA<TemplateLibraryState>()
              .having(
                (s) => s.status,
                'status',
                TemplateLibraryStatus.scanFailed,
              )
              .having(
                (s) => s.errorMessage,
                'errorMessage',
                'Inbox scan failed',
              ),
        ],
        verify: (_) {
          verifyNever(
            () => appEventBus.emit(const DataRefreshRequestedEvent()),
          );
        },
      );
    });

    group('scan progress', () {
      late MockJobPoller mockJobPoller;
      late StreamController<JobStatus> statusController;

      setUp(() {
        mockJobPoller = MockJobPoller();
        statusController = StreamController<JobStatus>.broadcast();
        when(
          () => mockJobPoller.statusStream,
        ).thenAnswer((_) => statusController.stream);
        when(() => mockJobPoller.start(any())).thenAnswer((_) {});
      });

      tearDown(() {
        statusController.close();
      });

      blocTest<TemplateLibraryCubit, TemplateLibraryState>(
        'updates progress and processed messages from poller',
        setUp: () {
          when(
            () => repository.fetchRegions(),
          ).thenAnswer((_) async => testRegions);
          when(
            () => repository.fetchTemplates(region: any(named: 'region')),
          ).thenAnswer((_) async => testTemplates);
          when(
            () => repository.fetchTemplates(),
          ).thenAnswer((_) async => testTemplates);
        },
        build: () => buildCubit(jobPoller: mockJobPoller),
        act: actAfterInit((cubit) {
          statusController.add(
            JobStatus(
              jobId: '123',
              type: 'scan',
              userId: 'user',
              status: 'running',
              progress: 50,
              metadata: {'processed': 42},
            ),
          );
        }),
        wait: const Duration(milliseconds: 100),
        skip: 1, // Skip init state
        expect: () => [
          isA<TemplateLibraryState>()
              .having((s) => s.scanProgress, 'scanProgress', 50)
              .having(
                (s) => s.scanProcessedMessages,
                'scanProcessedMessages',
                42,
              ),
        ],
      );
    });
  });
}
