import 'package:flutter_test/flutter_test.dart';
import 'package:growthbook_sdk_flutter/growthbook_sdk_flutter.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/feature_flags/eval_context.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags_service.dart';
import 'package:raydar_mobile/core/feature_flags/flag.dart';

class MockGrowthBookSDK extends Mock implements GrowthBookSDK {}

GBFeatureResult _result({required bool on, GBFeatureSource? source}) {
  return GBFeatureResult(
    on: on,
    off: !on,
    source: source ?? GBFeatureSource.defaultValue,
  );
}

void main() {
  setUpAll(() {
    registerFallbackValue(<String, dynamic>{});
  });

  group('FeatureFlagsService.isEnabled', () {
    test('returns flag.defaultValue when SDK is not initialized', () {
      final service = FeatureFlagsService(overrides: const {});
      expect(service.isEnabled(Flag.plusPaywall), isFalse);
    });

    test('returns true when override forces a false-default flag on', () {
      final service = FeatureFlagsService(
        overrides: const {'enable_plus_paywall': true},
      );
      expect(service.isEnabled(Flag.plusPaywall), isTrue);
    });

    test('returns false when override flips a true-default flag off', () {
      const killSwitch = Flag(key: 'some_killswitch', defaultValue: true);
      final service = FeatureFlagsService(
        overrides: const {'some_killswitch': false},
      );
      expect(service.isEnabled(killSwitch), isFalse);
    });

    test('override takes precedence over SDK eval', () {
      final mockSdk = MockGrowthBookSDK();
      when(() => mockSdk.evalFeature(any())).thenReturn(_result(on: true));
      final service = FeatureFlagsService(
        sdk: mockSdk,
        overrides: const {'enable_plus_paywall': false},
      );
      expect(service.isEnabled(Flag.plusPaywall), isFalse);
      verifyNever(() => mockSdk.evalFeature(any()));
    });

    test('returns SDK eval result when no override', () {
      final mockSdk = MockGrowthBookSDK();
      when(
        () => mockSdk.evalFeature('enable_plus_paywall'),
      ).thenReturn(_result(on: true));
      final service = FeatureFlagsService(sdk: mockSdk, overrides: const {});
      expect(service.isEnabled(Flag.plusPaywall), isTrue);
    });

    test('returns flag.defaultValue when SDK reports unknownFeature', () {
      final mockSdk = MockGrowthBookSDK();
      when(
        () => mockSdk.evalFeature(any()),
      ).thenReturn(_result(on: true, source: GBFeatureSource.unknownFeature));
      final service = FeatureFlagsService(sdk: mockSdk, overrides: const {});
      expect(service.isEnabled(Flag.plusPaywall), isFalse);
    });

    test('returns flag.defaultValue when SDK evalFeature throws', () {
      final mockSdk = MockGrowthBookSDK();
      when(() => mockSdk.evalFeature(any())).thenThrow(Exception('boom'));
      final service = FeatureFlagsService(sdk: mockSdk, overrides: const {});

      // Default false stays false.
      expect(service.isEnabled(Flag.plusPaywall), isFalse);

      // Kill-switch fails closed (default true wins).
      const killSwitch = Flag(key: 'kill', defaultValue: true);
      expect(service.isEnabled(killSwitch), isTrue);
    });
  });

  group('FeatureFlagsService context lifecycle', () {
    test(
      'updateContext before adoptSdk causes attributes to flush once SDK is ready',
      () async {
        final mockSdk = MockGrowthBookSDK();
        final service = FeatureFlagsService(overrides: const {});

        await service.updateContext(
          const EvalContext(userHash: 'abc', planTier: 'plus'),
        );

        verifyNever(() => mockSdk.setAttributes(any()));

        service.adoptSdk(mockSdk);

        final captured = verify(
          () => mockSdk.setAttributes(captureAny()),
        ).captured;
        final attrs = captured.single as Map<String, dynamic>;
        expect(attrs['id'], equals('abc'));
        expect(attrs['user_hash'], equals('abc'));
        expect(attrs['plan_tier'], equals('plus'));
      },
    );

    test('adoptSdk without a cached context does not call setAttributes', () {
      final mockSdk = MockGrowthBookSDK();
      final service = FeatureFlagsService(overrides: const {});
      service.adoptSdk(mockSdk);
      verifyNever(() => mockSdk.setAttributes(any()));
    });

    test('clearContext nulls the cached context', () async {
      final service = FeatureFlagsService(overrides: const {});
      await service.updateContext(const EvalContext(userHash: 'abc'));
      expect(service.context, isNotNull);
      await service.clearContext();
      expect(service.context, isNull);
    });

    test(
      'updateContext after SDK is ready forwards to setAttributes',
      () async {
        final mockSdk = MockGrowthBookSDK();
        final service = FeatureFlagsService(sdk: mockSdk, overrides: const {});
        await service.updateContext(const EvalContext(userHash: 'xyz'));
        final captured = verify(
          () => mockSdk.setAttributes(captureAny()),
        ).captured;
        final attrs = captured.single as Map<String, dynamic>;
        expect(attrs['user_hash'], equals('xyz'));
      },
    );
  });
}
