import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/features/senders/cubit/add_sender_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/events/app_event.dart';

class AddSenderCubit extends Cubit<AddSenderState> {
  AddSenderCubit({
    required SenderRepository repository,
    required JobRepository jobRepository,
    required AppEventBus appEventBus,
    required JobPoller jobPoller,
    this.triggerScanOnSuccess = true,
  }) : _repository = repository,
       _jobRepository = jobRepository,
       _appEventBus = appEventBus,
       _jobPoller = jobPoller,
       super(const AddSenderState()) {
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
              status: AddSenderStatus.success,
              scanProgress: 0,
              scanProcessedMessages: 0,
            ),
          );
        } else if (status.status == 'failed') {
          emit(
            state.copyWith(
              status: AddSenderStatus.scanFailed,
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
            status: AddSenderStatus.scanFailed,
            errorMessage: e.toString(),
          ),
        );
      },
    );
  }

  final SenderRepository _repository;
  final JobRepository _jobRepository;
  final AppEventBus _appEventBus;
  final JobPoller _jobPoller;
  final bool triggerScanOnSuccess;

  void updateProviderName(String value) {
    emit(state.copyWith(providerName: value));
  }

  void updateEmailPattern(String value) {
    emit(state.copyWith(emailPattern: value));
  }

  Future<void> submit() async {
    if (!state.isFormValid) return;

    emit(state.copyWith(status: AddSenderStatus.submitting));

    try {
      final sender = await _repository.createSender(
        providerName: state.providerName.trim(),
        emailProvider: SenderRepository.defaultEmailProvider,
        emailPattern: state.emailPattern.trim(),
      );
      if (isClosed) return;

      emit(state.copyWith(status: AddSenderStatus.scanning));

      if (triggerScanOnSuccess) {
        final jobId = await _jobRepository.startScan(
          lookbackDays: JobRepository.onboardingLookbackDays,
          senderIds: [sender.id],
        );
        if (isClosed) return;

        _jobPoller.start(jobId);
      } else {
        emit(state.copyWith(status: AddSenderStatus.success));
      }
    } on ApiException catch (e) {
      if (isClosed) return;
      if (e.code == 'CONFLICT') {
        AppLogger.info('Scan already running, ignoring 409');
        emit(state.copyWith(status: AddSenderStatus.success));
      } else {
        emit(
          state.copyWith(
            status: AddSenderStatus.failure,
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
