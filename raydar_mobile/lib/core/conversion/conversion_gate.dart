import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/conversion/conversion_prompt_store.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';

class ConversionGate {
  ConversionGate({
    required EntitlementCubit entitlement,
    required FeatureFlagsService featureFlags,
    required ConversionPromptStore store,
  }) : _entitlement = entitlement,
       _featureFlags = featureFlags,
       _store = store;

  final EntitlementCubit _entitlement;
  final FeatureFlagsService _featureFlags;
  final ConversionPromptStore _store;

  /// True when the user has no Plus access (paid and trial both grant Plus
  /// and are excluded).
  bool get isFree => !_entitlement.state.hasPlus;

  /// End of the current trial window, or null outside a trial.
  DateTime? get trialEndsAt => _entitlement.state.entitlement?.trialEndsAt;

  bool flagEnabled(Flag flag) => _featureFlags.isEnabled(flag);

  /// True when the per-trigger cooldown has elapsed (safe to show).
  Future<bool> cooldownElapsed(String triggerId, {Duration? cooldown}) =>
      _store.canShow(triggerId, cooldown: cooldown);
}
