import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/conversion/conversion_event.dart';
import 'package:raydar_mobile/core/conversion/conversion_gate.dart';
import 'package:raydar_mobile/core/conversion/prompt_style.dart';
import 'package:raydar_mobile/core/conversion/triggers/trial_ending_trigger.dart';
import 'package:raydar_mobile/core/feature_flags/flag.dart';

class MockConversionGate extends Mock implements ConversionGate {}

void main() {
  late TrialEndingTrigger trigger;
  late MockConversionGate gate;

  setUpAll(() {
    registerFallbackValue(Flag.conversionTrialEnding);
  });

  setUp(() {
    trigger = TrialEndingTrigger();
    gate = MockConversionGate();
  });

  test('style is banner', () {
    expect(trigger.style, PromptStyle.banner);
  });

  group('TrialEndingTrigger.observes', () {
    test('returns true for AppSessionStarted', () {
      expect(
        trigger.observes(const AppSessionStarted(accountAgeDays: 5)),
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

  group('TrialEndingTrigger.evaluate', () {
    const event = AppSessionStarted(accountAgeDays: 5);

    test('suppresses when flag is off', () async {
      when(() => gate.flagEnabled(any())).thenReturn(false);
      when(
        () => gate.trialEndsAt,
      ).thenReturn(DateTime.now().add(const Duration(days: 1)));

      final decision = await trigger.evaluate(event, gate);

      expect(decision.shouldShow, isFalse);
      verifyNever(() => gate.cooldownElapsed(any()));
    });

    test('suppresses when there is no trial (trialEndsAt null)', () async {
      when(() => gate.flagEnabled(any())).thenReturn(true);
      when(() => gate.trialEndsAt).thenReturn(null);

      final decision = await trigger.evaluate(event, gate);

      expect(decision.shouldShow, isFalse);
      verifyNever(() => gate.cooldownElapsed(any()));
    });

    test('suppresses when trial ended more than 3 days ago', () async {
      when(() => gate.flagEnabled(any())).thenReturn(true);
      when(
        () => gate.trialEndsAt,
      ).thenReturn(DateTime.now().subtract(const Duration(days: 10)));

      final decision = await trigger.evaluate(event, gate);

      expect(decision.shouldShow, isFalse);
    });

    test('suppresses when more than 3 days remain', () async {
      when(() => gate.flagEnabled(any())).thenReturn(true);
      when(
        () => gate.trialEndsAt,
      ).thenReturn(DateTime.now().add(const Duration(days: 10)));

      final decision = await trigger.evaluate(event, gate);

      expect(decision.shouldShow, isFalse);
    });

    test('suppresses when within cooldown', () async {
      when(() => gate.flagEnabled(any())).thenReturn(true);
      when(
        () => gate.trialEndsAt,
      ).thenReturn(DateTime.now().add(const Duration(days: 1)));
      when(() => gate.cooldownElapsed(any())).thenAnswer((_) async => false);

      final decision = await trigger.evaluate(event, gate);

      expect(decision.shouldShow, isFalse);
    });

    test(
      'shows with context line when inside the window and not in cooldown',
      () async {
        when(() => gate.flagEnabled(any())).thenReturn(true);
        when(
          () => gate.trialEndsAt,
        ).thenReturn(DateTime.now().add(const Duration(days: 1)));
        when(() => gate.cooldownElapsed(any())).thenAnswer((_) async => true);

        final decision = await trigger.evaluate(event, gate);

        expect(decision.shouldShow, isTrue);
        expect(decision.contextLine, isNotNull);
        expect(decision.contextLine, contains('trial'));
      },
    );
  });
}
