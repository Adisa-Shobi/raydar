import 'package:raydar_mobile/core/utils/validators.dart';

enum AddSenderStatus {
  initial,
  submitting,
  scanning,
  success,
  scanFailed,
  failure,
}

class AddSenderState {
  const AddSenderState({
    this.status = AddSenderStatus.initial,
    this.providerName = '',
    this.emailPattern = '',
    this.scanProgress = 0,
    this.scanProcessedMessages = 0,
    this.errorMessage,
  });

  final AddSenderStatus status;
  final String providerName;
  final String emailPattern;
  final int scanProgress;
  final int scanProcessedMessages;
  final String? errorMessage;

  bool get isFormValid =>
      providerName.trim().isNotEmpty &&
      Validators.isValidEmail(emailPattern.trim());

  AddSenderState copyWith({
    AddSenderStatus? status,
    String? providerName,
    String? emailPattern,
    int? scanProgress,
    int? scanProcessedMessages,
    String? errorMessage,
  }) {
    return AddSenderState(
      status: status ?? this.status,
      providerName: providerName ?? this.providerName,
      emailPattern: emailPattern ?? this.emailPattern,
      scanProgress: scanProgress ?? this.scanProgress,
      scanProcessedMessages:
          scanProcessedMessages ?? this.scanProcessedMessages,
      errorMessage: errorMessage,
    );
  }
}
