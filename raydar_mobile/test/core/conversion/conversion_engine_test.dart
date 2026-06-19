import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/conversion/conversion_engine.dart';
import 'package:raydar_mobile/core/conversion/conversion_event.dart';
import 'package:raydar_mobile/core/conversion/conversion_event_bus.dart';
import 'package:raydar_mobile/core/conversion/conversion_gate.dart';
import 'package:raydar_mobile/core/conversion/conversion_prompt_store.dart';
import 'package:raydar_mobile/core/conversion/conversion_trigger.dart';
import 'package:raydar_mobile/core/conversion/cubit/conversion_prompt_cubit.dart';
import 'package:raydar_mobile/core/conversion/cubit/conversion_prompt_state.dart';
import 'package:raydar_mobile/core/conversion/prompt_style.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:shared_preferences/shared_preferences.dart';

// Mocks

class MockEntitlementCubit extends Mock implements EntitlementCubit {}

class MockFeatureFlagsService extends Mock implements FeatureFlagsService {}

class MockConversionPromptStore extends Mock implements ConversionPromptStore {}

class MockConversionPromptCubit extends Mock implements ConversionPromptCubit {}

// Fake triggers

/// Always qualifies for TransactionsLoaded.
class _AlwaysShowTrigger implements ConversionTrigger {
  _AlwaysShowTrigger(this.id);

  @override
  final String id;

  @override
  Flag get flag => Flag.conversionTenure;

  @override
  int get showCap => 3;

  @override
  PromptStyle get style => PromptStyle.banner;

  @override
  bool observes(ConversionEvent event) => event is TransactionsLoaded;

  @override
  Future<TriggerDecision> evaluate(
    ConversionEvent event,
    ConversionGate gate,
  ) async => TriggerDecision.show('context');
}

/// Calls onEvaluate when evaluate is invoked.
class _CapturingTrigger implements ConversionTrigger {
  _CapturingTrigger({required this.onEvaluate});

  final void Function() onEvaluate;

  @override
  String get id => 'capturing';

  @override
  Flag get flag => Flag.conversionTenure;

  @override
  int get showCap => 3;

  @override
  PromptStyle get style => PromptStyle.banner;

  @override
  bool observes(ConversionEvent event) => event is TransactionsLoaded;

  @override
  Future<TriggerDecision> evaluate(
    ConversionEvent event,
    ConversionGate gate,
  ) async {
    onEvaluate();
    return TriggerDecision.suppress();
  }
}

/// Records id when evaluated; always suppresses.
class _TrackingTrigger implements ConversionTrigger {
  _TrackingTrigger(this.id, this._calls);

  @override
  final String id;
  final List<String> _calls;

  @override
  Flag get flag => Flag.conversionTenure;

  @override
  int get showCap => 3;

  @override
  PromptStyle get style => PromptStyle.banner;

  @override
  bool observes(ConversionEvent event) => event is TransactionsLoaded;

  @override
  Future<TriggerDecision> evaluate(
    ConversionEvent event,
    ConversionGate gate,
  ) async {
    _calls.add(id);
    return TriggerDecision.suppress();
  }
}

/// Always throws on evaluate.
class _ThrowingTrigger implements ConversionTrigger {
  @override
  String get id => 'throwing';

  @override
  Flag get flag => Flag.conversionTenure;

  @override
  int get showCap => 3;

  @override
  PromptStyle get style => PromptStyle.banner;

  @override
  bool observes(ConversionEvent event) => event is TransactionsLoaded;

  @override
  Future<TriggerDecision> evaluate(
    ConversionEvent event,
    ConversionGate gate,
  ) async => throw Exception('trigger error');
}

/// Returns show/suppress based on gate.isFree.
class _GateAwareTrigger implements ConversionTrigger {
  @override
  String get id => 'gate_aware';

  @override
  Flag get flag => Flag.conversionTenure;

  @override
  int get showCap => 3;

  @override
  PromptStyle get style => PromptStyle.banner;

  @override
  bool observes(ConversionEvent event) => event is TransactionsLoaded;

  @override
  Future<TriggerDecision> evaluate(
    ConversionEvent event,
    ConversionGate gate,
  ) async {
    if (!gate.isFree) return TriggerDecision.suppress();
    return TriggerDecision.show('free user');
  }
}

const _txEvent = TransactionsLoaded(recurringCount: 0);

void main() {
  late MockEntitlementCubit entitlement;
  late MockFeatureFlagsService featureFlags;
  late MockConversionPromptStore store;
  late MockConversionPromptCubit promptCubit;

  setUpAll(() {
    registerFallbackValue(
      const PromptRequest(
        triggerId: 'x',
        contextLine: 'y',
        style: PromptStyle.banner,
      ),
    );
    registerFallbackValue(Flag.conversionBus);
    SharedPreferences.setMockInitialValues({});
  });

  setUp(() {
    entitlement = MockEntitlementCubit();
    featureFlags = MockFeatureFlagsService();
    store = MockConversionPromptStore();
    promptCubit = MockConversionPromptCubit();

    when(() => featureFlags.isEnabled(Flag.conversionBus)).thenReturn(true);
    when(() => featureFlags.isEnabled(any())).thenReturn(true);
    when(() => store.canShow(any())).thenAnswer((_) async => true);
    when(() => store.withinGlobalCap()).thenAnswer((_) async => true);
    when(
      () => store.belowShowCap(any(), cap: any(named: 'cap')),
    ).thenAnswer((_) async => true);
    when(() => entitlement.state).thenReturn(const EntitlementState());
    when(() => promptCubit.request(any())).thenReturn(null);
    when(() => promptCubit.state).thenReturn(const ConversionPromptState());
  });

  /// Returns (engine, bus) so tests can emit events without private access.
  (ConversionEngine, ConversionEventBus) buildEngine(
    List<ConversionTrigger> triggers,
  ) {
    final bus = ConversionEventBus();
    final engine = ConversionEngine(
      bus: bus,
      triggers: triggers,
      entitlement: entitlement,
      featureFlags: featureFlags,
      store: store,
      promptCubit: promptCubit,
    );
    engine.start();
    return (engine, bus);
  }

  group('master flag off', () {
    test('_handle returns early; trigger evaluate never called', () async {
      when(() => featureFlags.isEnabled(Flag.conversionBus)).thenReturn(false);

      var evaluated = false;
      final (engine, bus) = buildEngine([
        _CapturingTrigger(onEvaluate: () => evaluated = true),
      ]);

      bus.emit(_txEvent);
      await Future<void>.delayed(Duration.zero);
      engine.dispose();

      expect(evaluated, isFalse);
      verifyNever(() => promptCubit.request(any()));
    });
  });

  group('trigger routing', () {
    test(
      'both triggers observing the same event have evaluate called',
      () async {
        final calls = <String>[];
        final (engine, bus) = buildEngine([
          _TrackingTrigger('t1', calls),
          _TrackingTrigger('t2', calls),
        ]);

        bus.emit(_txEvent);
        await Future<void>.delayed(Duration.zero);
        engine.dispose();

        expect(calls, containsAll(['t1', 't2']));
      },
    );

    test('first qualifying trigger wins; only one request call', () async {
      final (engine, bus) = buildEngine([
        _AlwaysShowTrigger('winner'),
        _AlwaysShowTrigger('loser'),
      ]);

      bus.emit(_txEvent);
      await Future<void>.delayed(Duration.zero);
      engine.dispose();

      final captured = verify(() => promptCubit.request(captureAny())).captured;
      expect(captured, hasLength(1));
      expect((captured.first as PromptRequest).triggerId, 'winner');
    });
  });

  group('error isolation', () {
    test(
      'throwing trigger does not prevent sibling from being evaluated',
      () async {
        final calls = <String>[];
        final (engine, bus) = buildEngine([
          _ThrowingTrigger(),
          _TrackingTrigger('sibling', calls),
        ]);

        bus.emit(_txEvent);
        await Future<void>.delayed(Duration.zero);
        engine.dispose();

        expect(calls, contains('sibling'));
      },
    );

    test('engine handles a second event after a trigger throws', () async {
      final calls = <String>[];
      final (engine, bus) = buildEngine([
        _ThrowingTrigger(),
        _TrackingTrigger('t', calls),
      ]);

      bus.emit(_txEvent);
      await Future<void>.delayed(Duration.zero);
      bus.emit(_txEvent);
      await Future<void>.delayed(Duration.zero);
      engine.dispose();

      expect(calls.length, greaterThanOrEqualTo(2));
    });
  });

  group('lifetime show cap', () {
    test('trigger qualifying but capped does not produce a request', () async {
      when(
        () => store.belowShowCap(any(), cap: any(named: 'cap')),
      ).thenAnswer((_) async => false);

      final (engine, bus) = buildEngine([_AlwaysShowTrigger('capped')]);

      bus.emit(_txEvent);
      await Future<void>.delayed(Duration.zero);
      engine.dispose();

      verifyNever(() => promptCubit.request(any()));
    });

    test(
      'capped trigger yields to next eligible trigger on same event',
      () async {
        when(
          () => store.belowShowCap('capped', cap: any(named: 'cap')),
        ).thenAnswer((_) async => false);
        when(
          () => store.belowShowCap('open', cap: any(named: 'cap')),
        ).thenAnswer((_) async => true);

        final (engine, bus) = buildEngine([
          _AlwaysShowTrigger('capped'),
          _AlwaysShowTrigger('open'),
        ]);

        bus.emit(_txEvent);
        await Future<void>.delayed(Duration.zero);
        engine.dispose();

        final captured = verify(
          () => promptCubit.request(captureAny()),
        ).captured;
        expect(captured, hasLength(1));
        expect((captured.first as PromptRequest).triggerId, 'open');
      },
    );
  });

  group('gate reads live entitlement state', () {
    test(
      'trigger suppresses after entitlement flips to Plus mid-session',
      () async {
        // Start as free — trigger should fire.
        when(() => entitlement.state).thenReturn(const EntitlementState());

        final (engine, bus) = buildEngine([_GateAwareTrigger()]);

        bus.emit(_txEvent);
        await Future<void>.delayed(Duration.zero);

        // Upgrade to Plus — subsequent events should suppress.
        when(() => entitlement.state).thenReturn(
          EntitlementState(entitlement: PlusEntitlement(hasPlus: true)),
        );

        bus.emit(_txEvent);
        await Future<void>.delayed(Duration.zero);
        engine.dispose();

        // Only one request — the post-upgrade event was suppressed.
        verify(() => promptCubit.request(any())).called(1);
      },
    );
  });
}
