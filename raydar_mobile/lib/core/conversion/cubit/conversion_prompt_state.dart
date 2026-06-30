import 'package:raydar_mobile/core/conversion/prompt_style.dart';

class PromptRequest {
  const PromptRequest({
    required this.triggerId,
    required this.contextLine,
    required this.style,
  });

  final String triggerId;
  final String contextLine;
  final PromptStyle style;
}

class ConversionPromptState {
  const ConversionPromptState({
    this.pending,
    this.active,
    this.isPresenting = false,
    this.isPaused = false,
  });

  /// A request waiting to claim the single-flight slot.
  final PromptRequest? pending;

  /// The request currently on screen.
  final PromptRequest? active;

  final bool isPresenting;

  /// True while at least one [ConversionPromptCubit.pausePresentation] hold is active.
  final bool isPaused;

  ConversionPromptState copyWith({
    PromptRequest? pending,
    bool clearPending = false,
    PromptRequest? active,
    bool clearActive = false,
    bool? isPresenting,
    bool? isPaused,
  }) {
    return ConversionPromptState(
      pending: clearPending ? null : (pending ?? this.pending),
      active: clearActive ? null : (active ?? this.active),
      isPresenting: isPresenting ?? this.isPresenting,
      isPaused: isPaused ?? this.isPaused,
    );
  }
}
