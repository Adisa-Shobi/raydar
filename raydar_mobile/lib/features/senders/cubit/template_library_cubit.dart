import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/senders/cubit/template_library_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

class TemplateLibraryCubit extends Cubit<TemplateLibraryState> {
  TemplateLibraryCubit({required SenderRepository repository})
    : _repository = repository,
      super(const TemplateLibraryState()) {
    _init();
  }

  final SenderRepository _repository;

  Future<void> _init() async {
    try {
      final results = await Future.wait([
        _repository.fetchRegions(),
        _repository.fetchTemplates(),
      ]);
      if (isClosed) return;

      emit(
        state.copyWith(
          regions: List.unmodifiable(results[0] as List),
          templates: List.unmodifiable(results[1] as List),
          isLoadingTemplates: false,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.warning('Could not load templates: ${e.message}');
      emit(state.copyWith(isLoadingTemplates: false, errorMessage: e.message));
    }
  }

  Future<void> selectRegion(String regionCode) async {
    emit(state.copyWith(selectedRegion: regionCode, isLoadingTemplates: true));

    try {
      final templates = await _repository.fetchTemplates(region: regionCode);
      if (isClosed) return;
      emit(
        state.copyWith(
          templates: List.unmodifiable(templates),
          isLoadingTemplates: false,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.warning('Could not load templates: ${e.message}');
      emit(state.copyWith(isLoadingTemplates: false, errorMessage: e.message));
    }
  }

  Future<void> clearRegion() async {
    emit(state.copyWith(selectedRegion: null, isLoadingTemplates: true));

    try {
      final templates = await _repository.fetchTemplates();
      if (isClosed) return;
      emit(
        state.copyWith(
          templates: List.unmodifiable(templates),
          isLoadingTemplates: false,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.warning('Could not load templates: ${e.message}');
      emit(state.copyWith(isLoadingTemplates: false, errorMessage: e.message));
    }
  }

  void toggleTemplate(String id) {
    final updated = Set<String>.from(state.selectedTemplateIds);
    if (updated.contains(id)) {
      updated.remove(id);
    } else {
      updated.add(id);
    }
    emit(state.copyWith(selectedTemplateIds: updated));
  }

  void updateSearchQuery(String query) {
    emit(state.copyWith(searchQuery: query));
  }

  Future<void> importSelected() async {
    if (state.selectedTemplateIds.isEmpty) return;

    emit(state.copyWith(status: TemplateLibraryStatus.importing));

    try {
      await _repository.importFromTemplates(
        templateIds: state.selectedTemplateIds.toList(),
        emailProvider: SenderRepository.defaultEmailProvider,
      );
      if (isClosed) return;
      emit(state.copyWith(status: TemplateLibraryStatus.success));
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: TemplateLibraryStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }
}
