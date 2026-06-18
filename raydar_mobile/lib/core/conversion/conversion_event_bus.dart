import 'dart:async';
import 'package:raydar_mobile/core/conversion/conversion_event.dart';

/// Broadcast channel for domain conversion facts.
/// Emit sites call [emit]; triggers subscribe via [on].
class ConversionEventBus {
  final StreamController<ConversionEvent> _ctrl =
      StreamController<ConversionEvent>.broadcast();

  /// Filter the broadcast stream to events of type [T].
  Stream<T> on<T extends ConversionEvent>() =>
      _ctrl.stream.where((e) => e is T).cast<T>();

  /// Publish a fact. No-ops after [dispose].
  void emit(ConversionEvent event) {
    if (_ctrl.isClosed) return;
    _ctrl.add(event);
  }

  void dispose() => _ctrl.close();
}
