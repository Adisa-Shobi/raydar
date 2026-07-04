import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/features/onboarding/cubit/welcome_sync_state.dart';

const welcomeTips = [
  'Raydar scans your email to find transactions automatically',
  'Connect the email accounts where you receive financial alerts',
  'Add senders so Raydar knows which emails to look for',
  'You can manage your senders anytime from Settings',
];

class WelcomeSyncCubit extends Cubit<WelcomeSyncState> {
  WelcomeSyncCubit({
    required JobRepository jobRepository,
    required AuthCubit authCubit,
    required JobPoller jobPoller,
  }) : _jobRepository = jobRepository,
       _authCubit = authCubit,
       _jobPoller = jobPoller,
       super(const WelcomeSyncState()) {
    _jobPoller.statusStream.listen(
      (status) {
        if (isClosed) return;

        final processed = status.metadata['processed'] as int? ?? 0;

        if (status.status == 'completed') {
          _tipTimer?.cancel();
          emit(
            state.copyWith(
              status: WelcomeSyncStatus.scanDone,
              processedCount: processed,
            ),
          );
        } else if (status.status == 'failed') {
          _tipTimer?.cancel();
          emit(
            state.copyWith(
              status: WelcomeSyncStatus.scanFailed,
              errorMessage: status.error ?? 'Scan failed',
            ),
          );
        } else {
          // Still running
          emit(state.copyWith(processedCount: processed));
        }
      },
      onError: (e) {
        if (isClosed) return;
        _tipTimer?.cancel();
        emit(
          state.copyWith(
            status: WelcomeSyncStatus.scanFailed,
            errorMessage: e.toString(),
          ),
        );
      },
    );
    _init();
  }

  final JobRepository _jobRepository;
  final AuthCubit _authCubit;
  final JobPoller _jobPoller;
  Timer? _tipTimer;

  Future<void> _init() async {
    if (isClosed) return;
    emit(state.copyWith(status: WelcomeSyncStatus.scanning));
    _startTipRotation();

    await _scanInbox();

    if (isClosed) return;
    // Stop tips when there's something concrete to show: a count (sync scan
    // with results) or an error. Keep them running for async scans and for
    // sync scans with zero results — in both cases the user is still waiting.
    final keepTips =
        state.status == WelcomeSyncStatus.scanDone &&
        (state.processedCount ?? 0) == 0;
    if (!keepTips) _tipTimer?.cancel();
  }

  Future<void> _scanInbox() async {
    try {
      final jobId = await _jobRepository.startScan();
      if (isClosed) return;

      _jobPoller.start(jobId);
    } on ApiException catch (e) {
      AppLogger.warning('Inbox scan failed to start: ${e.message}');
      if (isClosed) return;
      _tipTimer?.cancel();
      emit(
        state.copyWith(
          status: WelcomeSyncStatus.scanFailed,
          errorMessage: e.message,
        ),
      );
    }
  }

  Future<void> completeOnboarding() async {
    if (state.onboardingMarked) return;
    try {
      await _authCubit.markOnboardingComplete();
      if (isClosed) return;
      emit(state.copyWith(onboardingMarked: true));
    } catch (e, stackTrace) {
      AppLogger.error(
        'Could not persist onboarding state locally',
        e,
        stackTrace,
      );
    }
  }

  void _startTipRotation() {
    _tipTimer = Timer.periodic(const Duration(seconds: 4), (_) {
      if (isClosed) return;
      emit(
        state.copyWith(
          currentTipIndex: (state.currentTipIndex + 1) % welcomeTips.length,
        ),
      );
    });
  }

  @override
  Future<void> close() {
    _tipTimer?.cancel();
    _jobPoller.dispose();
    return super.close();
  }
}
