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
  final Set<String> _pauseReasons = {};

  /// Enqueues a prompt. Cooldown is recorded at display time, not here.
  void request(PromptRequest req) {
    if (state.isPresenting || state.pending != null) {
      _queue.add(req);
      return;
    }
    emit(state.copyWith(pending: req));
  }

  /// Claims the single-flight slot; returns null if the session cap is exhausted.
  /// Caller must invoke [confirmShown] once the prompt is actually shown.
  Future<PromptRequest?> beginPresenting() async {
    final req = state.pending;
    if (req == null) return null;
    final ok = await _store.withinGlobalCap();
    if (!ok) {
      _queue.clear();
      emit(state.copyWith(clearPending: true, isPresenting: false));
      return null;
    }
    emit(state.copyWith(clearPending: true, isPresenting: true, active: req));
    return req;
  }

  /// Records a real display. Dropped prompts must not call this — they must not burn the cooldown.
  Future<void> confirmShown(String triggerId) => _store.markShown(triggerId);

  /// Snoozes [triggerId] for 3 days without recording a show.
  /// The lifetime cap and session cap are unaffected.
  Future<void> snooze(String triggerId) => _store.snooze(triggerId);

  /// Cancels a pending prompt without recording a show. Use when the
  /// presentation context is gone before [beginPresenting] was called.
  void cancelPending() {
    _queue.clear();
    emit(
      state.copyWith(
        clearPending: true,
        clearActive: true,
        isPresenting: false,
      ),
    );
  }

  /// Advances the queue after the sheet or banner closes.
  void endPresenting() {
    final next = _queue.isNotEmpty ? _queue.removeFirst() : null;
    emit(state.copyWith(pending: next, clearActive: true, isPresenting: false));
  }

  /// Holds prompt presentation while [reason] is active.
  /// Reasons compose; presentation resumes only when every hold is released.
  void pausePresentation(String reason) {
    if (!_pauseReasons.add(reason)) return;
    if (!state.isPaused) emit(state.copyWith(isPaused: true));
  }

  /// Releases [reason]. When the last hold clears, the [isPaused] → false
  /// emission re-triggers any pending prompt via the host's [listenWhen].
  void resumePresentation(String reason) {
    if (!_pauseReasons.remove(reason)) return;
    if (_pauseReasons.isEmpty && state.isPaused) {
      emit(state.copyWith(isPaused: false));
    }
  }
}
