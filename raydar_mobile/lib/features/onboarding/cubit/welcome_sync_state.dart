const _sentinel = Object();

enum WelcomeSyncStatus { initial, scanning, scanDone, scanFailed, ready }

class WelcomeSyncState {
  const WelcomeSyncState({
    this.status = WelcomeSyncStatus.initial,
    this.currentTipIndex = 0,
    this.onboardingMarked = false,
    this.processedCount,
    this.isAsyncScan = false,
    this.errorMessage,
  });

  final WelcomeSyncStatus status;
  final int currentTipIndex;
  final bool onboardingMarked;
  final int? processedCount;
  final bool isAsyncScan;
  final String? errorMessage;

  WelcomeSyncState copyWith({
    WelcomeSyncStatus? status,
    int? currentTipIndex,
    bool? onboardingMarked,
    Object? processedCount = _sentinel,
    bool? isAsyncScan,
    Object? errorMessage = _sentinel,
  }) {
    return WelcomeSyncState(
      status: status ?? this.status,
      currentTipIndex: currentTipIndex ?? this.currentTipIndex,
      onboardingMarked: onboardingMarked ?? this.onboardingMarked,
      processedCount: processedCount == _sentinel
          ? this.processedCount
          : processedCount as int?,
      isAsyncScan: isAsyncScan ?? this.isAsyncScan,
      errorMessage: errorMessage == _sentinel
          ? this.errorMessage
          : errorMessage as String?,
    );
  }
}
