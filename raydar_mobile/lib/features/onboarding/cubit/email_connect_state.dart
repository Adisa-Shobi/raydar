import 'package:raydar_mobile/core/models/connected_provider.dart';
import 'package:raydar_mobile/core/models/email_provider.dart';

enum EmailConnectStatus {
  initial,
  loading,
  launched,
  checking,
  scanning,
  done,
  failure,
}

class EmailConnectState {
  const EmailConnectState({
    this.status = EmailConnectStatus.initial,
    this.isLoadingProviders = true,
    this.providers = const [],
    this.connectedProviders = const [],
    this.connectingProvider,
    this.disconnectingProvider,
    this.isScanning = false,
    this.scanProgress = 0,
    this.scanProcessedMessages = 0,
    this.errorMessage,
  });

  final EmailConnectStatus status;
  final bool isLoadingProviders;
  final List<EmailProvider> providers;
  final List<ConnectedProvider> connectedProviders;
  final String? connectingProvider;
  final String? disconnectingProvider;
  final bool isScanning;
  final int scanProgress;
  final int scanProcessedMessages;
  final String? errorMessage;

  EmailConnectState copyWith({
    EmailConnectStatus? status,
    bool? isLoadingProviders,
    List<EmailProvider>? providers,
    List<ConnectedProvider>? connectedProviders,
    String? connectingProvider,
    String? disconnectingProvider,
    bool? isScanning,
    int? scanProgress,
    int? scanProcessedMessages,
    String? errorMessage,
  }) {
    return EmailConnectState(
      status: status ?? this.status,
      isLoadingProviders: isLoadingProviders ?? this.isLoadingProviders,
      providers: providers ?? this.providers,
      connectedProviders: connectedProviders ?? this.connectedProviders,
      connectingProvider: connectingProvider ?? this.connectingProvider,
      disconnectingProvider: disconnectingProvider,
      isScanning: isScanning ?? this.isScanning,
      scanProgress: scanProgress ?? this.scanProgress,
      scanProcessedMessages:
          scanProcessedMessages ?? this.scanProcessedMessages,
      errorMessage: errorMessage,
    );
  }
}
