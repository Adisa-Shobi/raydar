import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/conversion/conversion_event.dart';
import 'package:raydar_mobile/core/conversion/conversion_gate.dart';
import 'package:raydar_mobile/core/conversion/conversion_trigger.dart';
import 'package:raydar_mobile/core/conversion/prompt_style.dart';
import 'package:raydar_mobile/core/feature_flags/flag.dart';

/// Fires on every qualifying AppSessionStarted, throttled by the per-trigger cooldown.
/// `gate.trialEndsAt` is only set while a trial is active, so this self-suppresses
/// for paid users and for anyone who never had a trial.
class TrialEndingTrigger implements ConversionTrigger {
  static const String triggerId = 'trial_ending';
  static const int _windowDays = 3;

  @override
  String get id => triggerId;

  @override
  Flag get flag => Flag.conversionTrialEnding;

  @override
  int get showCap => 3;

  @override
  PromptStyle get style => PromptStyle.banner;

  @override
  bool observes(ConversionEvent event) => event is AppSessionStarted;

  @override
  Future<TriggerDecision> evaluate(
    ConversionEvent event,
    ConversionGate gate,
  ) async {
    if (!gate.flagEnabled(flag)) return TriggerDecision.suppress();
    final trialEndsAt = gate.trialEndsAt;
    if (trialEndsAt == null) return TriggerDecision.suppress();

    final now = DateTime.now();
    if (trialEndsAt.isBefore(now)) return TriggerDecision.suppress();
    if (trialDaysLeft(trialEndsAt, now) > _windowDays) {
      return TriggerDecision.suppress();
    }
    if (!await gate.cooldownElapsed(id)) return TriggerDecision.suppress();
    return TriggerDecision.show(
      "Your trial ends soon. Keep everything with Plus.",
    );
  }
}
