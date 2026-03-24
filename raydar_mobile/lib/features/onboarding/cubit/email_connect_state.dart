import 'package:raydar_mobile/core/models/email_provider.dart';

enum EmailConnectStatus { initial, loading, launched, checking, done, failure }

class EmailConnectState {
  const EmailConnectState({
    this.status = EmailConnectStatus.initial,
    this.isLoadingProviders = true,
    this.providers = const [],
    this.connectedProviders = const {},
    this.connectingProvider,
    this.errorMessage,
  });

  final EmailConnectStatus status;
  final bool isLoadingProviders;
  final List<EmailProvider> providers;
  final Set<String> connectedProviders;
  final String? connectingProvider;
  final String? errorMessage;

  EmailConnectState copyWith({
    EmailConnectStatus? status,
    bool? isLoadingProviders,
    List<EmailProvider>? providers,
    Set<String>? connectedProviders,
    String? connectingProvider,
    String? errorMessage,
  }) {
    return EmailConnectState(
      status: status ?? this.status,
      isLoadingProviders: isLoadingProviders ?? this.isLoadingProviders,
      providers: providers ?? this.providers,
      connectedProviders: connectedProviders ?? this.connectedProviders,
      connectingProvider: connectingProvider ?? this.connectingProvider,
      errorMessage: errorMessage,
    );
  }
}
