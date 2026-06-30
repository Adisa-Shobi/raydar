import 'dart:async';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/conversion/conversion_event.dart';
import 'package:raydar_mobile/core/conversion/conversion_event_bus.dart';
import 'package:raydar_mobile/core/conversion/conversion_gate.dart';
import 'package:raydar_mobile/core/conversion/conversion_prompt_store.dart';
import 'package:raydar_mobile/core/conversion/conversion_trigger.dart';
import 'package:raydar_mobile/core/conversion/cubit/conversion_prompt_cubit.dart';
import 'package:raydar_mobile/core/conversion/cubit/conversion_prompt_state.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';

class ConversionEngine {
  ConversionEngine({
    required ConversionEventBus bus,
    required List<ConversionTrigger> triggers,
    required EntitlementCubit entitlement,
    required FeatureFlagsService featureFlags,
    required ConversionPromptStore store,
    required ConversionPromptCubit promptCubit,
  }) : _bus = bus,
       _triggers = triggers,
       _entitlement = entitlement,
       _featureFlags = featureFlags,
       _store = store,
       _promptCubit = promptCubit;

  final ConversionEventBus _bus;
  final List<ConversionTrigger> _triggers;
  final EntitlementCubit _entitlement;
  final FeatureFlagsService _featureFlags;
  final ConversionPromptStore _store;
  final ConversionPromptCubit _promptCubit;

  StreamSubscription<ConversionEvent>? _sub;

  /// Call once at app startup after DI is ready.
  void start() {
    _sub = _bus.on<ConversionEvent>().listen(
      _handle,
      onError: (Object err, StackTrace st) {
        AppLogger.error('ConversionEngine stream error', err, st);
      },
    );
  }

  Future<void> _handle(ConversionEvent event) async {
    if (!_featureFlags.isEnabled(Flag.conversionBus)) return;

    PromptRequest? winner;

    // Gate state is live — _entitlement.state is read on each getter call.
    final gate = ConversionGate(
      entitlement: _entitlement,
      featureFlags: _featureFlags,
      store: _store,
    );

    for (final trigger in _triggers) {
      if (!trigger.observes(event)) continue;
      try {
        final decision = await trigger.evaluate(event, gate);
        if (!decision.shouldShow) continue;
        if (!await _store.belowShowCap(trigger.id, cap: trigger.showCap)) {
          continue;
        }
        winner = PromptRequest(
          triggerId: trigger.id,
          contextLine: decision.contextLine ?? '',
          style: trigger.style,
        );
        break;
      } catch (err, st) {
        AppLogger.error(
          'ConversionEngine: trigger ${trigger.id} threw',
          err,
          st,
        );
      }
    }

    if (winner != null) {
      _promptCubit.request(winner);
    }
  }

  void dispose() {
    _sub?.cancel();
  }
}
