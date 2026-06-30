import 'package:raydar_mobile/core/conversion/conversion_event.dart';
import 'package:raydar_mobile/core/conversion/conversion_gate.dart';
import 'package:raydar_mobile/core/conversion/prompt_style.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';

/// A conversion trigger. Implement and register in [conversion_registry.dart].
abstract class ConversionTrigger {
  /// Stable key for flag lookup, cooldown storage, and analytics.
  String get id;

  /// Per-trigger feature flag. Default false; enable per region/cohort.
  Flag get flag;

  /// Lifetime show cap. Override to set a trigger-specific limit.
  int get showCap;

  /// How the prompt is presented when this trigger fires.
  PromptStyle get style;

  /// True when this trigger handles [event]. Use a type check, not a Type value.
  bool observes(ConversionEvent event);

  /// Evaluates [event] against the gate.
  /// Check sync gates before async (cooldownElapsed) to avoid unnecessary storage I/O.
  Future<TriggerDecision> evaluate(ConversionEvent event, ConversionGate gate);
}

class TriggerDecision {
  const TriggerDecision._({required this.shouldShow, this.contextLine});

  factory TriggerDecision.show(String contextLine) =>
      TriggerDecision._(shouldShow: true, contextLine: contextLine);

  // Const singleton — suppress is the hot path.
  static const TriggerDecision _suppressInstance = TriggerDecision._(
    shouldShow: false,
  );

  static TriggerDecision suppress() => _suppressInstance;

  final bool shouldShow;
  final String? contextLine;
}
