import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/conversion/conversion_event.dart';
import 'package:raydar_mobile/core/conversion/conversion_gate.dart';
import 'package:raydar_mobile/core/conversion/prompt_style.dart';
import 'package:raydar_mobile/core/conversion/triggers/tenure_trigger.dart';
import 'package:raydar_mobile/core/feature_flags/flag.dart';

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
}
