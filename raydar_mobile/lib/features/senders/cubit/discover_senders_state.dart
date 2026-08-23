import 'package:raydar_mobile/core/models/models.dart';

const _sentinel = Object();

enum DiscoverSendersStatus {
  /// Cache loaded (or empty), no discovery running. Settings entry point.
  idle,
  discovering,
  ready,

  /// A discovery request was blocked client-side, or the server returned
  /// 429, and [DiscoverSendersState.retryAfterUntil] is still in the future.
  rateLimited,
  submitting,
  scanning,

  /// Senders were added but the follow-up scan hit its own rate limit —
  /// unlike [rateLimited], this is a real error: nothing will pick up the
  /// new senders until the user retries.
  scanFailed,
  done,
  failure,
}

/// A manually-added sender that hasn't been persisted yet.
class CustomSenderEntry {
  const CustomSenderEntry({
    required this.providerName,
    required this.emailPattern,
  });

  final String providerName;
  final String emailPattern;
}

class DiscoverSendersState {
  const DiscoverSendersState({
    this.status = DiscoverSendersStatus.idle,
    this.discoveryProgress = 0,
    this.candidates = const [],
    this.selectedEmails = const {},
    this.manualSenders = const [],
    this.errorMessage,
    this.lastDiscoveredAt,
    this.retryAfterUntil,
  });

  final DiscoverSendersStatus status;
  final int discoveryProgress;
  final List<SenderCandidate> candidates;
  final Set<String> selectedEmails;
  final List<CustomSenderEntry> manualSenders;
  final String? errorMessage;
  final DateTime? lastDiscoveredAt;
  final DateTime? retryAfterUntil;

  int get totalSelected => selectedEmails.length + manualSenders.length;

  bool get isBusy =>
      status == DiscoverSendersStatus.discovering ||
      status == DiscoverSendersStatus.submitting ||
      status == DiscoverSendersStatus.scanning;

  bool get isSubmitting =>
      status == DiscoverSendersStatus.submitting ||
      status == DiscoverSendersStatus.scanning;

  /// True while [retryAfterUntil] is still in the future.
  bool isCoolingDown([DateTime? now]) {
    final until = retryAfterUntil;
    return until != null && until.isAfter(now ?? DateTime.now());
  }

  DiscoverSendersState copyWith({
    DiscoverSendersStatus? status,
    int? discoveryProgress,
    List<SenderCandidate>? candidates,
    Set<String>? selectedEmails,
    List<CustomSenderEntry>? manualSenders,
    Object? errorMessage = _sentinel,
    Object? lastDiscoveredAt = _sentinel,
    Object? retryAfterUntil = _sentinel,
  }) {
    return DiscoverSendersState(
      status: status ?? this.status,
      discoveryProgress: discoveryProgress ?? this.discoveryProgress,
      candidates: candidates ?? this.candidates,
      selectedEmails: selectedEmails ?? this.selectedEmails,
      manualSenders: manualSenders ?? this.manualSenders,
      errorMessage: errorMessage == _sentinel
          ? this.errorMessage
          : errorMessage as String?,
      lastDiscoveredAt: lastDiscoveredAt == _sentinel
          ? this.lastDiscoveredAt
          : lastDiscoveredAt as DateTime?,
      retryAfterUntil: retryAfterUntil == _sentinel
          ? this.retryAfterUntil
          : retryAfterUntil as DateTime?,
    );
  }
}

/// "Last scanned 2h ago" / "You haven't scanned yet".
String lastScannedLabel(DateTime? lastDiscoveredAt) {
  if (lastDiscoveredAt == null) return "You haven't scanned yet";
  final elapsed = DateTime.now().difference(lastDiscoveredAt);
  if (elapsed.inMinutes < 1) return 'Last scanned just now';
  if (elapsed.inMinutes < 60) {
    return 'Last scanned ${elapsed.inMinutes} min ago';
  }
  if (elapsed.inHours < 24) return 'Last scanned ${elapsed.inHours}h ago';
  return 'Last scanned ${elapsed.inDays}d ago';
}

/// Minutes remaining until [retryAfterUntil], rounded up.
int minutesLeft(DateTime? retryAfterUntil) {
  if (retryAfterUntil == null) return 0;
  final remaining = retryAfterUntil.difference(DateTime.now());
  if (remaining.isNegative) return 0;
  return (remaining.inSeconds / 60).ceil();
}
