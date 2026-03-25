import 'package:raydar_mobile/core/models/models.dart';

enum ManageSendersStatus { initial, loading, success, failure }

class ManageSendersState {
  const ManageSendersState({
    this.status = ManageSendersStatus.initial,
    this.senders = const [],
    this.errorMessage,
  });

  final ManageSendersStatus status;
  final List<Sender> senders;
  final String? errorMessage;

  int get activeCount => senders.where((s) => s.isActive).length;

  ManageSendersState copyWith({
    ManageSendersStatus? status,
    List<Sender>? senders,
    String? errorMessage,
  }) {
    return ManageSendersState(
      status: status ?? this.status,
      senders: senders ?? this.senders,
      errorMessage: errorMessage,
    );
  }
}
