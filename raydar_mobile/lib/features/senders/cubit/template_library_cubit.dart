import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/features/senders/cubit/template_library_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/events/app_event.dart';

class TemplateLibraryCubit extends Cubit<TemplateLibraryState> {
  TemplateLibraryCubit({
    required SenderRepository repository,
    required JobRepository jobRepository,
    required AppEventBus appEventBus,
    required JobPoller jobPoller,
    this.triggerScanOnSuccess = true,
  }) : _repository = repository,
       _jobRepository = jobRepository,
       _appEventBus = appEventBus,
       _jobPoller = jobPoller,
       super(const TemplateLibraryState()) {
    _jobPoller.statusStream.listen(
      (status) {
        if (isClosed) return;
        if (status.status != 'completed' && status.status != 'failed') {
          emit(
            state.copyWith(
              scanProgress: status.progress,
              scanProcessedMessages: status.metadata['processed'] as int? ?? 0,
            ),
          );
        }

        if (status.status == 'completed') {
          _appEventBus.emit(const DataRefreshRequestedEvent());
          emit(
            state.copyWith(
              status: TemplateLibraryStatus.success,
              scanProgress: 0,
              scanProcessedMessages: 0,
            ),
          );
        } else if (status.status == 'failed') {
          emit(
            state.copyWith(
              status: TemplateLibraryStatus.scanFailed,
              errorMessage: status.error ?? 'Scan failed',
              scanProgress: 0,
              scanProcessedMessages: 0,
            ),
          );
        }
      },
      onError: (e) {
        if (isClosed) return;
        emit(
          state.copyWith(
            status: TemplateLibraryStatus.scanFailed,
            errorMessage: e.toString(),
          ),
        );
      },
    );
    _init();
  }

  final SenderRepository _repository;
  final JobRepository _jobRepository;
  final AppEventBus _appEventBus;
  final JobPoller _jobPoller;
  final bool triggerScanOnSuccess;

  Future<void> _init() async {
    try {
      final results = await Future.wait([
        _repository.fetchRegions(),
        _repository.fetchTemplates(),
      ]);
      if (isClosed) return;

      emit(
        state.copyWith(
          regions: List.unmodifiable(results[0] as List),
          templates: List.unmodifiable(results[1] as List),
          isLoadingTemplates: false,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.warning('Could not load templates: ${e.message}');
      emit(state.copyWith(isLoadingTemplates: false, errorMessage: e.message));
    }
  }

  Future<void> selectRegion(String regionCode) async {
    emit(state.copyWith(selectedRegion: regionCode, isLoadingTemplates: true));

    try {
      final templates = await _repository.fetchTemplates(region: regionCode);
      if (isClosed) return;
      emit(
        state.copyWith(
          templates: List.unmodifiable(templates),
          isLoadingTemplates: false,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.warning('Could not load templates: ${e.message}');
      emit(state.copyWith(isLoadingTemplates: false, errorMessage: e.message));
    }
  }

  Future<void> clearRegion() async {
    emit(state.copyWith(selectedRegion: null, isLoadingTemplates: true));

    try {
      final templates = await _repository.fetchTemplates();
      if (isClosed) return;
      emit(
        state.copyWith(
          templates: List.unmodifiable(templates),
          isLoadingTemplates: false,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.warning('Could not load templates: ${e.message}');
      emit(state.copyWith(isLoadingTemplates: false, errorMessage: e.message));
    }
  }

  void toggleTemplate(String id) {
    final updated = Set<String>.from(state.selectedTemplateIds);
    if (updated.contains(id)) {
      updated.remove(id);
    } else {
      updated.add(id);
    }
    emit(state.copyWith(selectedTemplateIds: updated));
  }

  void updateSearchQuery(String query) {
    emit(state.copyWith(searchQuery: query));
  }

  Future<void> importSelected() async {
    if (state.selectedTemplateIds.isEmpty) return;

    emit(state.copyWith(status: TemplateLibraryStatus.importing));

    try {
      final senders = await _repository.importFromTemplates(
        templateIds: state.selectedTemplateIds.toList(),
        emailProvider: SenderRepository.defaultEmailProvider,
      );
      if (isClosed) return;

      emit(state.copyWith(status: TemplateLibraryStatus.scanning));

      if (triggerScanOnSuccess) {
        final jobId = await _jobRepository.startScan(
          lookbackDays: JobRepository.onboardingLookbackDays,
          senderIds: senders.map((s) => s.id).toList(),
        );
        if (isClosed) return;

        _jobPoller.start(jobId);
      } else {
        emit(state.copyWith(status: TemplateLibraryStatus.success));
      }
    } on ApiException catch (e) {
      if (isClosed) return;
      if (e.code == 'CONFLICT') {
        // Scan already running, just clear the scanning state so user can proceed
        AppLogger.info('Scan already running, ignoring 409');
        emit(state.copyWith(status: TemplateLibraryStatus.success));
      } else {
        emit(
          state.copyWith(
            status: TemplateLibraryStatus.failure,
            errorMessage: e.message,
          ),
        );
      }
    }
  }

  @override
  Future<void> close() {
    _jobPoller.dispose();
    return super.close();
  }
}
