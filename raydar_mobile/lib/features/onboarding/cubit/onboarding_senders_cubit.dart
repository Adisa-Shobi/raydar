import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_state.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

class OnboardingSendersCubit extends Cubit<OnboardingSendersState> {
  OnboardingSendersCubit({
    required SenderRepository senderRepository,
    required OnboardingRepository onboardingRepository,
    required AuthCubit authCubit,
  }) : _senderRepo = senderRepository,
       _onboardingRepo = onboardingRepository,
       _authCubit = authCubit,
       super(const OnboardingSendersState()) {
    _init();
  }

  final SenderRepository _senderRepo;
  final OnboardingRepository _onboardingRepo;
  final AuthCubit _authCubit;

  Future<void> _init() async {
    try {
      final results = await Future.wait([
        _senderRepo.fetchRegions(),
        _senderRepo.fetchTemplates(),
      ]);
      if (isClosed) return;

      final regions = results[0] as List;
      final templates = results[1] as List;

      emit(
        state.copyWith(
          regions: List.unmodifiable(regions),
          templates: List.unmodifiable(templates),
          isLoadingTemplates: false,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.warning('Could not load templates: ${e.message}');
      emit(
        state.copyWith(
          status: OnboardingSendersStatus.failure,
          isLoadingTemplates: false,
          errorMessage: e.message,
        ),
      );
    }
  }

  Future<void> selectRegion(String regionCode) async {
    emit(state.copyWith(selectedRegion: regionCode, isLoadingTemplates: true));

    try {
      final templates = await _senderRepo.fetchTemplates(region: regionCode);
      if (isClosed) return;
      emit(
        state.copyWith(
          templates: List.unmodifiable(templates),
          isLoadingTemplates: false,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.warning('Could not load templates for region: ${e.message}');
      emit(state.copyWith(isLoadingTemplates: false, errorMessage: e.message));
    }
  }

  Future<void> clearRegion() async {
    emit(state.copyWith(selectedRegion: null, isLoadingTemplates: true));

    try {
      final templates = await _senderRepo.fetchTemplates();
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

  void toggleTemplate(String templateId) {
    final updated = Set<String>.from(state.selectedTemplateIds);
    if (updated.contains(templateId)) {
      updated.remove(templateId);
    } else {
      updated.add(templateId);
    }
    emit(state.copyWith(selectedTemplateIds: updated));
  }

  void toggleCustomExpanded() {
    emit(state.copyWith(isCustomExpanded: !state.isCustomExpanded));
  }

  void updateCustomProviderName(String value) {
    emit(state.copyWith(customProviderName: value));
  }

  void updateCustomEmailPattern(String value) {
    emit(state.copyWith(customEmailPattern: value));
  }

  void addCustomSender() {
    if (!state.isCustomFormValid) return;

    final entry = CustomSenderEntry(
      providerName: state.customProviderName.trim(),
      emailPattern: state.customEmailPattern.trim(),
    );

    emit(
      state.copyWith(
        customSenders: [...state.customSenders, entry],
        customProviderName: '',
        customEmailPattern: '',
      ),
    );
  }

  void removeCustomSender(int index) {
    final updated = List<CustomSenderEntry>.of(state.customSenders)
      ..removeAt(index);
    emit(state.copyWith(customSenders: updated));
  }

  Future<void> proceed() async {
    emit(state.copyWith(status: OnboardingSendersStatus.submitting));

    try {
      if (state.selectedTemplateIds.isNotEmpty) {
        await _senderRepo.importFromTemplates(
          templateIds: state.selectedTemplateIds.toList(),
          emailProvider: SenderRepository.defaultEmailProvider,
        );
      }

      if (state.customSenders.isNotEmpty) {
        await _senderRepo.bulkCreate(
          senders: [
            for (final e in state.customSenders)
              (
                providerName: e.providerName,
                emailProvider: SenderRepository.defaultEmailProvider,
                emailPattern: e.emailPattern,
              ),
          ],
        );
      }
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: OnboardingSendersStatus.failure,
          errorMessage: e.message,
        ),
      );
      return;
    }

    await _completeOnboarding();
    if (isClosed) return;
    emit(state.copyWith(status: OnboardingSendersStatus.done));
  }

  Future<void> skip() async {
    emit(state.copyWith(status: OnboardingSendersStatus.submitting));
    await _completeOnboarding();
    if (isClosed) return;
    emit(state.copyWith(status: OnboardingSendersStatus.done));
  }

  Future<void> _completeOnboarding() async {
    try {
      await _onboardingRepo.completeOnboarding();
    } on ApiException catch (e) {
      AppLogger.warning('Could not notify backend of onboarding: ${e.message}');
    }
    try {
      await _authCubit.markOnboardingComplete();
    } catch (e, stackTrace) {
      AppLogger.error(
        'Could not persist onboarding state locally',
        e,
        stackTrace,
      );
    }
  }
}
