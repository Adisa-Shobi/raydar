import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/senders/cubit/my_submissions_state.dart';
import 'package:raydar_mobile/features/senders/data/template_submission_repository.dart';

/// Loads the caller's bank template submissions for the "My Submissions"
/// screen. This list is the source of truth for submission status.
class MySubmissionsCubit extends Cubit<MySubmissionsState> {
  MySubmissionsCubit({required TemplateSubmissionRepository repository})
    : _repository = repository,
      super(const MySubmissionsState());

  final TemplateSubmissionRepository _repository;

  Future<void> load() async {
    emit(state.copyWith(status: MySubmissionsStatus.loading));
    try {
      final submissions = await _repository.listMine();
      if (isClosed) return;
      emit(
        state.copyWith(
          status: MySubmissionsStatus.success,
          submissions: submissions,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: MySubmissionsStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  /// Refetch without clearing the current list (pull-to-refresh / on re-entry).
  Future<void> refresh() => load();
}
