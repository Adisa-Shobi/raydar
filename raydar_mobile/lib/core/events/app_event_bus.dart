import 'dart:async';
import 'package:raydar_mobile/core/events/app_event.dart';

class AppEventBus {
  final StreamController<AppEvent> _ctrl =
      StreamController<AppEvent>.broadcast();

  Stream<T> on<T extends AppEvent>() =>
      _ctrl.stream.where((e) => e is T).cast<T>();

  void emit(AppEvent event) {
    if (!_ctrl.isClosed) {
      _ctrl.add(event);
    }
  }

  void dispose() {
    _ctrl.close();
  }
}
