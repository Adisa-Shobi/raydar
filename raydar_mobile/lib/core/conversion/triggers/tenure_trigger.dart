import 'package:raydar_mobile/core/conversion/conversion_event.dart';
import 'package:raydar_mobile/core/conversion/conversion_gate.dart';
import 'package:raydar_mobile/core/conversion/conversion_trigger.dart';
import 'package:raydar_mobile/core/feature_flags/flag.dart';

/// Fires on every qualifying AppSessionStarted, throttled by the per-trigger cooldown.
class TenureTrigger implements ConversionTrigger {
  static const int _thresholdDays = 30;

  @override
  String get id => 'tenure';

  @override
  Flag get flag => Flag.conversionTenure;

  @override
  int get showCap => 3;

  @override
  bool observes(ConversionEvent event) => event is AppSessionStarted;

  @override
  Future<TriggerDecision> evaluate(
    ConversionEvent event,
    ConversionGate gate,
  ) async {
    final e = event as AppSessionStarted;
    if (!gate.flagEnabled(flag)) return TriggerDecision.suppress();
    if (!gate.isFree) return TriggerDecision.suppress();
    if (e.accountAgeDays < _thresholdDays) return TriggerDecision.suppress();
    if (!await gate.cooldownElapsed(id)) return TriggerDecision.suppress();
    return TriggerDecision.show(
      "You've been with us for over a month — unlock everything with Plus.",
    );
  }
}
