import 'package:raydar_mobile/core/models/models.dart';

const _sentinel = Object();

enum OnboardingSendersStatus { discovering, ready, submitting, done, failure }

/// A manually-added sender that hasn't been persisted yet.
class CustomSenderEntry {
  const CustomSenderEntry({
    required this.providerName,
    required this.emailPattern,
  });

  final String providerName;
  final String emailPattern;
}

class OnboardingSendersState {
  const OnboardingSendersState({
    this.status = OnboardingSendersStatus.discovering,
    this.discoveryProgress = 0,
    this.candidates = const [],
    this.selectedEmails = const {},
    this.manualSenders = const [],
    this.errorMessage,
  });

  final OnboardingSendersStatus status;
  final int discoveryProgress;
  final List<SenderCandidate> candidates;
  final Set<String> selectedEmails;
  final List<CustomSenderEntry> manualSenders;
  final String? errorMessage;

  int get totalSelected => selectedEmails.length + manualSenders.length;

  OnboardingSendersState copyWith({
    OnboardingSendersStatus? status,
    int? discoveryProgress,
    List<SenderCandidate>? candidates,
    Set<String>? selectedEmails,
    List<CustomSenderEntry>? manualSenders,
    Object? errorMessage = _sentinel,
  }) {
    return OnboardingSendersState(
      status: status ?? this.status,
      discoveryProgress: discoveryProgress ?? this.discoveryProgress,
      candidates: candidates ?? this.candidates,
      selectedEmails: selectedEmails ?? this.selectedEmails,
      manualSenders: manualSenders ?? this.manualSenders,
      errorMessage: errorMessage == _sentinel
          ? this.errorMessage
          : errorMessage as String?,
    );
  }
}
