import 'dart:collection';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/conversion/conversion_prompt_store.dart';
import 'package:raydar_mobile/core/conversion/cubit/conversion_prompt_state.dart';

class ConversionPromptCubit extends Cubit<ConversionPromptState> {
  ConversionPromptCubit({required ConversionPromptStore store})
    : _store = store,
      super(const ConversionPromptState());

  final ConversionPromptStore _store;
  final Queue<PromptRequest> _queue = Queue<PromptRequest>();

  /// Enqueues a prompt. Cooldown is recorded at display time, not here.
  void request(PromptRequest req) {
    if (state.isPresenting || state.pending != null) {
      _queue.add(req);
      return;
    }
    emit(state.copyWith(pending: req));
  }

  /// Claims the single-flight slot. Returns null if the session cap is exhausted.
  /// The caller must invoke [confirmShown] once the paywall is actually displayed.
  Future<PromptRequest?> beginPresenting() async {
    final req = state.pending;
    if (req == null) return null;
    final ok = await _store.withinGlobalCap();
    if (!ok) {
      _queue.clear();
      emit(state.copyWith(clearPending: true, isPresenting: false));
      return null;
    }
    emit(state.copyWith(clearPending: true, isPresenting: true));
    return req;
  }

  /// Records a real display. Call only once the paywall is confirmed to show —
  /// dropped prompts (e.g. context unmounted) must not burn the cooldown.
  Future<void> confirmShown(String triggerId) => _store.markShown(triggerId);

  /// Cancels a pending prompt without recording a show. Use when the
  /// presentation context is gone before [beginPresenting] was called.
  void cancelPending() {
    _queue.clear();
    emit(state.copyWith(clearPending: true, isPresenting: false));
  }

  /// Advances the queue after the sheet closes.
  void endPresenting() {
    final next = _queue.isNotEmpty ? _queue.removeFirst() : null;
    emit(state.copyWith(pending: next, isPresenting: false));
  }
}
