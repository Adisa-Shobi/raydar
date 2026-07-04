import 'dart:async';

import 'package:clock/clock.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';

/// Generic fetch-on-an-interval polling engine. Fetches [T] for an id every
/// [pollInterval], emitting each result via [stream], until [isTerminal]
/// matches (if given) or [maxPollDuration] elapses (then the stream emits a
/// [TimeoutException]).
class Poller<T> {
  Poller({
    required Future<T> Function(String id) fetch,
    bool Function(T value)? isTerminal,
    this.pollInterval = const Duration(seconds: 2),
    this.maxPollDuration = const Duration(minutes: 5),
  }) : _fetch = fetch,
       _isTerminal = isTerminal;

  final Future<T> Function(String id) _fetch;
  final bool Function(T value)? _isTerminal;
  final Duration pollInterval;
  final Duration maxPollDuration;

  Timer? _pollTimer;
  DateTime? _startTime;
  String? _id;

  final _controller = StreamController<T>.broadcast();

  Stream<T> get stream => _controller.stream;

  void start(String id) {
    stop();
    _id = id;
    _startTime = clock.now();
    _pollTimer = Timer.periodic(pollInterval, (_) => _poll());
    // Trigger an immediate poll
    _poll();
  }

  void stop() {
    _pollTimer?.cancel();
    _pollTimer = null;
    _id = null;
  }

  Future<void> _poll() async {
    final id = _id;
    if (id == null) {
      stop();
      return;
    }

    if (clock.now().difference(_startTime!) >= maxPollDuration) {
      stop();
      _controller.addError(
        TimeoutException('Polling timed out after $maxPollDuration'),
      );
      return;
    }

    try {
      final value = await _fetch(id);

      // start() may have moved on to a new id while this await was in
      // flight; a stale result must not reach the stream or stop the poll
      // for the id that's now active.
      if (_id != id || _controller.isClosed) return;

      _controller.add(value);

      if (_isTerminal?.call(value) ?? false) stop();
    } on ApiException catch (e) {
      AppLogger.warning('Poll failed for $id: ${e.message}');
      // Transient error, keep polling
    } catch (e, st) {
      AppLogger.error('Unexpected error polling $id', e, st);
      // Let it keep polling in case it recovers, unless it's a fatal error
    }
  }

  void dispose() {
    stop();
    _controller.close();
  }
}
