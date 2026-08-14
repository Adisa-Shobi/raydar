import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/conversion/conversion_event.dart';
import 'package:raydar_mobile/core/conversion/conversion_gate.dart';
import 'package:raydar_mobile/core/conversion/conversion_prompt_store.dart';
import 'package:raydar_mobile/core/conversion/prompt_style.dart';
import 'package:raydar_mobile/core/conversion/triggers/tenure_trigger.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags_service.dart';
import 'package:raydar_mobile/core/feature_flags/flag.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../../helpers/mocks.dart';

class MockConversionGate extends Mock implements ConversionGate {}

void main() {
  late TenureTrigger trigger;
  late MockConversionGate gate;

  setUpAll(() {
    registerFallbackValue(Flag.conversionTenure);
  });

  setUp(() {
    trigger = TenureTrigger();
    gate = MockConversionGate();
  });

  test('style is banner', () {
    expect(trigger.style, PromptStyle.banner);
  });

  group('TenureTrigger.observes', () {
    test('returns true for AppSessionStarted', () {
      expect(
        trigger.observes(const AppSessionStarted(accountAgeDays: 30)),
        isTrue,
      );
    });

    test('returns false for TransactionsLoaded', () {
      expect(
        trigger.observes(const TransactionsLoaded(recurringCount: 0)),
        isFalse,
      );
    });
  });

  group('TenureTrigger.evaluate', () {
    const baseEvent = AppSessionStarted(accountAgeDays: 30);

    test('suppresses when flag is off', () async {
      when(() => gate.flagEnabled(any())).thenReturn(false);
      when(() => gate.isFree).thenReturn(true);

      final decision = await trigger.evaluate(baseEvent, gate);

      expect(decision.shouldShow, isFalse);
      verifyNever(() => gate.cooldownElapsed(any()));
    });

    test('suppresses when user has Plus (isFree = false)', () async {
      when(() => gate.flagEnabled(any())).thenReturn(true);
      when(() => gate.isFree).thenReturn(false);

      final decision = await trigger.evaluate(baseEvent, gate);

      expect(decision.shouldShow, isFalse);
      verifyNever(() => gate.cooldownElapsed(any()));
    });

    test('suppresses when accountAgeDays < 30', () async {
      when(() => gate.flagEnabled(any())).thenReturn(true);
      when(() => gate.isFree).thenReturn(true);

      const event = AppSessionStarted(accountAgeDays: 29);
      final decision = await trigger.evaluate(event, gate);

      expect(decision.shouldShow, isFalse);
      verifyNever(() => gate.cooldownElapsed(any()));
    });

    test('suppresses when within cooldown', () async {
      when(() => gate.flagEnabled(any())).thenReturn(true);
      when(() => gate.isFree).thenReturn(true);
      when(() => gate.cooldownElapsed(any())).thenAnswer((_) async => false);

      final decision = await trigger.evaluate(baseEvent, gate);

      expect(decision.shouldShow, isFalse);
    });

    test(
      'shows with context line when accountAgeDays >= 30 and not in cooldown',
      () async {
        when(() => gate.flagEnabled(any())).thenReturn(true);
        when(() => gate.isFree).thenReturn(true);
        when(() => gate.cooldownElapsed(any())).thenAnswer((_) async => true);

        final decision = await trigger.evaluate(baseEvent, gate);

        expect(decision.shouldShow, isTrue);
        expect(decision.contextLine, isNotNull);
        expect(decision.contextLine, contains('month'));
      },
    );
  });

  group('TenureTrigger self-suppression during a real trial (real gate)', () {
    // Confirms the invariant TenureTrigger relies on rather than editing the
    // trigger: ConversionGate.isFree is false while a trial is active, so an
    // old (30+ day) trial account never sees the tenure banner mid-trial.
    test('suppresses when the entitlement is a live trial', () async {
      final repo = MockBillingRepository();
      when(() => repo.fetchEntitlement()).thenAnswer(
        (_) async => PlusEntitlement(
          hasPlus: true,
          source: 'trial',
          inTrial: true,
          trialStartedAt: DateTime.now().subtract(const Duration(days: 40)),
          trialEndsAt: DateTime.now().add(const Duration(days: 10)),
        ),
      );
      final billing = MockBillingService();
      when(() => billing.addCustomerInfoUpdateListener(any())).thenReturn(null);
      final entitlementCubit = EntitlementCubit(
        repository: repo,
        billing: billing,
      );
      await entitlementCubit.refresh();

      SharedPreferences.setMockInitialValues({});
      final realGate = ConversionGate(
        entitlement: entitlementCubit,
        featureFlags: FeatureFlagsService(
          overrides: {Flag.conversionTenure.key: true},
        ),
        store: ConversionPromptStore(await SharedPreferences.getInstance()),
      );

      expect(realGate.isFree, isFalse);

      final decision = await TenureTrigger().evaluate(
        const AppSessionStarted(accountAgeDays: 45),
        realGate,
      );

      expect(decision.shouldShow, isFalse);
    });

    // Documents a known fail-open: a cubit that hasn't refreshed yet reports
    // hasPlus = false (entitlement?.hasPlus ?? false), so isFree reads true.
    // This is why the auth listener now awaits EntitlementCubit.refresh()
    // before emitting AppSessionStarted — see service_locator.dart.
    test('treats a not-yet-loaded entitlement as free (fails open)', () async {
      final billing = MockBillingService();
      when(() => billing.addCustomerInfoUpdateListener(any())).thenReturn(null);
      final entitlementCubit = EntitlementCubit(
        repository: MockBillingRepository(),
        billing: billing,
      );

      SharedPreferences.setMockInitialValues({});
      final realGate = ConversionGate(
        entitlement: entitlementCubit,
        featureFlags: FeatureFlagsService(
          overrides: {Flag.conversionTenure.key: true},
        ),
        store: ConversionPromptStore(await SharedPreferences.getInstance()),
      );

      expect(realGate.isFree, isTrue);
    });
  });
}
