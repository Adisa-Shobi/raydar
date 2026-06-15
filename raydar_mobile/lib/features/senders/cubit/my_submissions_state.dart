import 'package:raydar_mobile/core/models/models.dart';

const _sentinel = Object();

enum MySubmissionsStatus { initial, loading, success, failure }

class MySubmissionsState {
  const MySubmissionsState({
    this.status = MySubmissionsStatus.initial,
    this.submissions = const [],
    this.errorMessage,
  });

  final MySubmissionsStatus status;
  final List<TemplateSubmission> submissions;
  final String? errorMessage;

  MySubmissionsState copyWith({
    MySubmissionsStatus? status,
    List<TemplateSubmission>? submissions,
    Object? errorMessage = _sentinel,
  }) {
    return MySubmissionsState(
      status: status ?? this.status,
      submissions: submissions ?? this.submissions,
      errorMessage: errorMessage == _sentinel
          ? this.errorMessage
          : errorMessage as String?,
    );
  }
}
