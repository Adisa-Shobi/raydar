class PromptRequest {
  const PromptRequest({required this.triggerId, required this.contextLine});
  final String triggerId;
  final String contextLine;
}

class ConversionPromptState {
  const ConversionPromptState({this.pending, this.isPresenting = false});

  final PromptRequest? pending;
  final bool isPresenting;

  ConversionPromptState copyWith({
    PromptRequest? pending,
    bool? isPresenting,
    bool clearPending = false,
  }) {
    return ConversionPromptState(
      pending: clearPending ? null : (pending ?? this.pending),
      isPresenting: isPresenting ?? this.isPresenting,
    );
  }
}
