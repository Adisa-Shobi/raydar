import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/welcome_sync_state.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';

const welcomeTips = [
  'Raydar scans your email to find transactions automatically',
  'Connect the email accounts where you receive financial alerts',
  'Add senders so Raydar knows which emails to look for',
  'You can manage your senders anytime from Settings',
];

class WelcomeSyncCubit extends Cubit<WelcomeSyncState> {
  WelcomeSyncCubit({
    required OnboardingRepository onboardingRepository,
    required AuthCubit authCubit,
  }) : _onboardingRepo = onboardingRepository,
       _authCubit = authCubit,
       super(const WelcomeSyncState()) {
    _init();
  }

  final OnboardingRepository _onboardingRepo;
  final AuthCubit _authCubit;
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
        (state.isAsyncScan || (state.processedCount ?? 0) == 0);
    if (!keepTips) _tipTimer?.cancel();
  }

  Future<void> _scanInbox() async {
    try {
      final result = await _onboardingRepo.scanInbox();
      if (isClosed) return;
      emit(
        state.copyWith(
          status: WelcomeSyncStatus.scanDone,
          processedCount: result.processed,
          isAsyncScan: result.isAsync,
        ),
      );
    } on ApiException catch (e) {
      AppLogger.warning('Inbox scan failed: ${e.message}');
      if (isClosed) return;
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
    return super.close();
  }
}
