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
    // The AI parse path routinely runs past the old fast-scan budget, so this
    // is a wait budget for the user, not a job deadline — the scan keeps
    // going server-side after this and the poller still gets its chance.
    Duration backgroundAfter = const Duration(seconds: 20),
  }) : _jobRepository = jobRepository,
       _authCubit = authCubit,
       _jobPoller = jobPoller,
       _backgroundAfter = backgroundAfter,
       super(const WelcomeSyncState()) {
    _jobPoller.statusStream.listen(
      (status) {
        if (isClosed) return;

        final processed = status.metadata['processed'] as int? ?? 0;

        if (status.status == 'completed') {
          _cancelTimers();
          emit(
            state.copyWith(
              status: WelcomeSyncStatus.scanDone,
              processedCount: processed,
            ),
          );
        } else if (status.status == 'failed') {
          _cancelTimers();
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
        // The poller's own 5-minute cap surfaces as a TimeoutException — the
        // job is still running server-side, so this isn't a real failure,
        // just a sign the user's been waiting too long in-app. In practice
        // _backgroundTimer already fired well before this (backgroundAfter <<
        // maxPollDuration); this is the fallback if that's ever not true.
        if (e is TimeoutException) {
          _handOffToBackground();
          return;
        }
        _cancelTimers();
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
  final Duration _backgroundAfter;
  Timer? _tipTimer;
  Timer? _backgroundTimer;

  Future<void> _init() async {
    if (isClosed) return;
    emit(state.copyWith(status: WelcomeSyncStatus.scanning));
    _startTipRotation();

    await _scanInbox();
  }

  Future<void> _scanInbox() async {
    try {
      final jobId = await _jobRepository.startScan(
        lookbackDays: JobRepository.onboardingLookbackDays,
      );
      if (isClosed) return;

      // Assigned before start() so an immediate poll that somehow resolves
      // synchronously can't race the timer's own assignment.
      _backgroundTimer = Timer(_backgroundAfter, _handOffToBackground);
      _jobPoller.start(jobId);
    } catch (e) {
      AppLogger.warning('Inbox scan failed to start: $e');
      if (isClosed) return;
      _cancelTimers();
      emit(
        state.copyWith(
          status: WelcomeSyncStatus.scanFailed,
          errorMessage: e is ApiException ? e.message : 'Could not start scan',
        ),
      );
    }
  }

  /// Unblocks the screen while the scan keeps running server-side; the
  /// completion push is what tells the user it finished.
  void _handOffToBackground() {
    if (isClosed || state.status != WelcomeSyncStatus.scanning) return;
    emit(state.copyWith(status: WelcomeSyncStatus.backgrounding));
  }

  void _cancelTimers() {
    _tipTimer?.cancel();
    _backgroundTimer?.cancel();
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
    _cancelTimers();
    _jobPoller.dispose();
    return super.close();
  }
}
