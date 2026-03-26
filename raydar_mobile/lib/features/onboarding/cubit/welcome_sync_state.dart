enum WelcomeSyncStatus { initial, ready }

class WelcomeSyncState {
  const WelcomeSyncState({
    this.status = WelcomeSyncStatus.initial,
    this.currentTipIndex = 0,
    this.onboardingMarked = false,
  });

  final WelcomeSyncStatus status;
  final int currentTipIndex;
  final bool onboardingMarked;

  WelcomeSyncState copyWith({
    WelcomeSyncStatus? status,
    int? currentTipIndex,
    bool? onboardingMarked,
  }) {
    return WelcomeSyncState(
      status: status ?? this.status,
      currentTipIndex: currentTipIndex ?? this.currentTipIndex,
      onboardingMarked: onboardingMarked ?? this.onboardingMarked,
    );
  }
}
