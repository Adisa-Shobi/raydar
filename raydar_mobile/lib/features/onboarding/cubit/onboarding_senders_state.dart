import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/utils/validators.dart';

const _sentinel = Object();

enum OnboardingSendersStatus { initial, submitting, done, failure }

/// A custom sender entry that hasn't been persisted yet.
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
    this.status = OnboardingSendersStatus.initial,
    this.regions = const [],
    this.selectedRegion,
    this.templates = const [],
    this.selectedTemplateIds = const {},
    this.isLoadingTemplates = true,
    this.customProviderName = '',
    this.customEmailPattern = '',
    this.customSenders = const [],
    this.isCustomExpanded = false,
    this.errorMessage,
  });

  final OnboardingSendersStatus status;
  final List<Region> regions;
  final String? selectedRegion;
  final List<SenderTemplate> templates;
  final Set<String> selectedTemplateIds;
  final bool isLoadingTemplates;
  final String customProviderName;
  final String customEmailPattern;
  final List<CustomSenderEntry> customSenders;
  final bool isCustomExpanded;
  final String? errorMessage;

  int get totalSelected => selectedTemplateIds.length + customSenders.length;

  bool get isCustomFormValid =>
      customProviderName.trim().isNotEmpty &&
      Validators.isValidEmail(customEmailPattern.trim());

  OnboardingSendersState copyWith({
    OnboardingSendersStatus? status,
    List<Region>? regions,
    Object? selectedRegion = _sentinel,
    List<SenderTemplate>? templates,
    Set<String>? selectedTemplateIds,
    bool? isLoadingTemplates,
    String? customProviderName,
    String? customEmailPattern,
    List<CustomSenderEntry>? customSenders,
    bool? isCustomExpanded,
    String? errorMessage,
  }) {
    return OnboardingSendersState(
      status: status ?? this.status,
      regions: regions ?? this.regions,
      selectedRegion: selectedRegion == _sentinel
          ? this.selectedRegion
          : selectedRegion as String?,
      templates: templates ?? this.templates,
      selectedTemplateIds: selectedTemplateIds ?? this.selectedTemplateIds,
      isLoadingTemplates: isLoadingTemplates ?? this.isLoadingTemplates,
      customProviderName: customProviderName ?? this.customProviderName,
      customEmailPattern: customEmailPattern ?? this.customEmailPattern,
      customSenders: customSenders ?? this.customSenders,
      isCustomExpanded: isCustomExpanded ?? this.isCustomExpanded,
      errorMessage: errorMessage,
    );
  }
}
