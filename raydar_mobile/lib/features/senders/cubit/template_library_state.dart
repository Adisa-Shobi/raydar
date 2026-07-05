import 'package:raydar_mobile/core/models/models.dart';

enum TemplateLibraryStatus {
  initial,
  importing,
  scanning,
  success,
  scanFailed,
  failure,
}

class TemplateLibraryState {
  const TemplateLibraryState({
    this.status = TemplateLibraryStatus.initial,
    this.regions = const [],
    this.selectedRegion,
    this.templates = const [],
    this.selectedTemplateIds = const {},
    this.searchQuery = '',
    this.isLoadingTemplates = true,
    this.scanProgress = 0,
    this.scanProcessedMessages = 0,
    this.errorMessage,
  });

  final TemplateLibraryStatus status;
  final List<Region> regions;
  final String? selectedRegion;
  final List<SenderTemplate> templates;
  final Set<String> selectedTemplateIds;
  final String searchQuery;
  final bool isLoadingTemplates;
  final int scanProgress;
  final int scanProcessedMessages;
  final String? errorMessage;

  List<SenderTemplate> get filteredTemplates {
    if (searchQuery.isEmpty) return templates;
    final query = searchQuery.toLowerCase();
    return templates
        .where((t) => t.providerName.toLowerCase().contains(query))
        .toList();
  }

  TemplateLibraryState copyWith({
    TemplateLibraryStatus? status,
    List<Region>? regions,
    Object? selectedRegion = _sentinel,
    List<SenderTemplate>? templates,
    Set<String>? selectedTemplateIds,
    String? searchQuery,
    bool? isLoadingTemplates,
    int? scanProgress,
    int? scanProcessedMessages,
    String? errorMessage,
  }) {
    return TemplateLibraryState(
      status: status ?? this.status,
      regions: regions ?? this.regions,
      selectedRegion: selectedRegion == _sentinel
          ? this.selectedRegion
          : selectedRegion as String?,
      templates: templates ?? this.templates,
      selectedTemplateIds: selectedTemplateIds ?? this.selectedTemplateIds,
      searchQuery: searchQuery ?? this.searchQuery,
      isLoadingTemplates: isLoadingTemplates ?? this.isLoadingTemplates,
      scanProgress: scanProgress ?? this.scanProgress,
      scanProcessedMessages:
          scanProcessedMessages ?? this.scanProcessedMessages,
      errorMessage: errorMessage,
    );
  }
}

const _sentinel = Object();
