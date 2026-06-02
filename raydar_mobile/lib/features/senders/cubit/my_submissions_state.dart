import 'package:raydar_mobile/core/models/models.dart';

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
    String? errorMessage,
  }) {
    return MySubmissionsState(
      status: status ?? this.status,
      submissions: submissions ?? this.submissions,
      errorMessage: errorMessage,
    );
  }
}
