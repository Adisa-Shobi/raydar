import 'package:raydar_mobile/core/utils/copy_with_sentinel.dart';

enum WelcomeSyncStatus { initial, scanning, scanDone, scanFailed }

class WelcomeSyncState {
  const WelcomeSyncState({
    this.status = WelcomeSyncStatus.initial,
    this.currentTipIndex = 0,
    this.onboardingMarked = false,
    this.processedCount,
    this.errorMessage,
  });

  final WelcomeSyncStatus status;
  final int currentTipIndex;
  final bool onboardingMarked;
  final int? processedCount;
  final String? errorMessage;

  WelcomeSyncState copyWith({
    WelcomeSyncStatus? status,
    int? currentTipIndex,
    bool? onboardingMarked,
    Object? processedCount = copyWithSentinel,
    Object? errorMessage = copyWithSentinel,
  }) {
    return WelcomeSyncState(
      status: status ?? this.status,
      currentTipIndex: currentTipIndex ?? this.currentTipIndex,
      onboardingMarked: onboardingMarked ?? this.onboardingMarked,
      processedCount: processedCount == copyWithSentinel
          ? this.processedCount
          : processedCount as int?,
      errorMessage: errorMessage == copyWithSentinel
          ? this.errorMessage
          : errorMessage as String?,
    );
  }
}
