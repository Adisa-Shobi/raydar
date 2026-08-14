import 'dart:async';

import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:purchases_flutter/purchases_flutter.dart';
import 'package:raydar_mobile/core/billing/billing_exception.dart';
import 'package:raydar_mobile/core/billing/plus_entitlement.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/plus/cubit/plus_paywall_cubit.dart';
import 'package:raydar_mobile/features/plus/cubit/plus_paywall_state.dart';

import '../../../helpers/mocks.dart';

class _MockOffering extends Mock implements Offering {}

class _MockPackage extends Mock implements Package {}

class _MockStoreProduct extends Mock implements StoreProduct {}

class _MockPurchaseResult extends Mock implements PurchaseResult {}

class _MockCustomerInfo extends Mock implements CustomerInfo {}

class _MockEntitlementInfos extends Mock implements EntitlementInfos {}

const _freeEntitlement = PlusEntitlement(hasPlus: false);

// Trial purchase (server-confirmed in-trial) vs the paid `testPlusEntitlement`.
// A store trial is a paid subscription in its free-trial phase: source='paid',
// in_trial=true.
final _trialEntitlement = PlusEntitlement(
  hasPlus: true,
  source: 'paid',
  status: 'active',
  inTrial: true,
  expiresAt: DateTime(2026, 6, 18),
);

Package _package({
  required double price,
  required String priceString,
  IntroductoryPrice? intro,
}) {
  final product = _MockStoreProduct();
  when(() => product.price).thenReturn(price);
  when(() => product.priceString).thenReturn(priceString);
  when(() => product.identifier).thenReturn('prod_$priceString');
  when(() => product.introductoryPrice).thenReturn(intro);
  final pkg = _MockPackage();
  when(() => pkg.storeProduct).thenReturn(product);
  return pkg;
}

Offering _offering({Package? monthly, Package? annual}) {
  final offering = _MockOffering();
  when(() => offering.monthly).thenReturn(monthly);
  when(() => offering.annual).thenReturn(annual);
  return offering;
}

CustomerInfo _customerInfo({required bool active}) {
  final ent = _MockEntitlementInfos();
  when(() => ent.active).thenReturn(active ? {'plus': _FakeEntitlement()} : {});
  final info = _MockCustomerInfo();
  when(() => info.entitlements).thenReturn(ent);
  return info;
}

class _FakeEntitlement extends Mock implements EntitlementInfo {}

void main() {
  late MockBillingService billing;
  late MockBillingRepository repository;

  setUpAll(() {
    registerFallbackValue(_MockPackage());
  });

  setUp(() {
    billing = MockBillingService();
    repository = MockBillingRepository();
  });

  final monthly = _package(price: 3.99, priceString: r'$3.99');
  final annual = _package(
    price: 29.00,
    priceString: r'$29.00',
    intro: const IntroductoryPrice(0, 'Free', 'P14D', 1, PeriodUnit.day, 14),
  );

  PlusPaywallCubit buildCubit({Map<String, bool>? flagOverrides}) =>
      PlusPaywallCubit(
        billing: billing,
        repository: repository,
        featureFlags: FeatureFlagsService(overrides: flagOverrides ?? {}),
        pollInterval: Duration.zero,
        pollAttempts: 3,
      );

  void stubOfferings({Package? m, Package? a, bool eligible = true}) {
    when(
      () => billing.getCurrentOffering(),
    ).thenAnswer((_) async => _offering(monthly: m, annual: a));
    when(
      () => billing.isEligibleForIntroOffer(any()),
    ).thenAnswer((_) async => eligible);
  }

  group('freeTrialLabel (real RC intro period, never hardcoded)', () {
    test('formats the actual intro period', () {
      expect(
        freeTrialLabel(
          _package(
            price: 29,
            priceString: 'x',
            intro: const IntroductoryPrice(
              0,
              'Free',
              'P14D',
              1,
              PeriodUnit.day,
              14,
            ),
          ),
        ),
        '14-day',
      );
      expect(
        freeTrialLabel(
          _package(
            price: 29,
            priceString: 'x',
            intro: const IntroductoryPrice(
              0,
              'Free',
              'P1M',
              1,
              PeriodUnit.month,
              1,
            ),
          ),
        ),
        '1-month',
      );
    });

    test('null when no intro, a paid intro, or a null package', () {
      expect(freeTrialLabel(_package(price: 29, priceString: 'x')), isNull);
      expect(
        freeTrialLabel(
          _package(
            price: 29,
            priceString: 'x',
            intro: const IntroductoryPrice(
              1.99,
              r'$1.99',
              'P1W',
              1,
              PeriodUnit.week,
              1,
            ),
          ),
        ),
        isNull,
      );
      expect(freeTrialLabel(null), isNull);
    });
  });

  group('load', () {
    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'emits loaded with packages, savings, and annual default',
      setUp: () => stubOfferings(m: monthly, a: annual),
      build: () => buildCubit(flagOverrides: {'enable_plus_feature_ai': true}),
      act: (c) => c.load(),
      verify: (c) {
        expect(c.state.status, PlusPaywallStatus.loaded);
        expect(c.state.plan, PlusPlan.annual);
        expect(c.state.savingsPercent, 39); // 1 - 29/(3.99*12) ≈ 39%
        expect(c.state.selectedTrialEligible, isTrue);
        expect(c.state.visibleFeatures.length, 2);
      },
    );

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'renders only feature rows whose flag is enabled',
      setUp: () => stubOfferings(m: monthly, a: annual),
      build: () => buildCubit(flagOverrides: {'enable_plus_feature_ai': true}),
      act: (c) => c.load(),
      verify: (c) {
        expect(c.state.visibleFeatures.length, 2);
        expect(
          c.state.visibleFeatures.any(
            (f) => f.title == 'AI auto-categorization',
          ),
          isTrue,
        );
      },
    );

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'falls back to the full catalog when every feature flag is off',
      setUp: () => stubOfferings(m: monthly, a: annual),
      build: () => buildCubit(),
      act: (c) => c.load(),
      verify: (c) => expect(c.state.visibleFeatures.length, 3),
    );

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'renders budget alerts when only that flag is on',
      setUp: () => stubOfferings(m: monthly, a: annual),
      build: () => buildCubit(
        flagOverrides: {'enable_plus_feature_budget_alerts': true},
      ),
      act: (c) => c.load(),
      verify: (c) {
        expect(c.state.visibleFeatures.length, 1);
        expect(
          c.state.visibleFeatures.any((f) => f.title == 'Spending alerts'),
          isTrue,
        );
      },
    );

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'emits noOfferings when the current offering has no packages',
      setUp: () => stubOfferings(),
      build: buildCubit,
      act: (c) => c.load(),
      verify: (c) => expect(c.state.status, PlusPaywallStatus.noOfferings),
    );

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'emits noOfferings when getCurrentOffering throws BillingException',
      setUp: () {
        when(() => billing.getCurrentOffering()).thenThrow(
          const BillingException(code: 'storeProblemError', message: 'x'),
        );
      },
      build: buildCubit,
      act: (c) => c.load(),
      verify: (c) => expect(c.state.status, PlusPaywallStatus.noOfferings),
    );

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'marks trial ineligible when RC reports the user used their trial',
      setUp: () => stubOfferings(m: monthly, a: annual, eligible: false),
      build: buildCubit,
      act: (c) => c.load(),
      verify: (c) => expect(c.state.selectedTrialEligible, isFalse),
    );

    test(
      'tracks intro eligibility per plan, not a single cached bool',
      () async {
        when(
          () => billing.getCurrentOffering(),
        ).thenAnswer((_) async => _offering(monthly: monthly, annual: annual));
        // Annual trial already used; monthly still eligible.
        when(
          () => billing.isEligibleForIntroOffer(r'prod_$29.00'),
        ).thenAnswer((_) async => false);
        when(
          () => billing.isEligibleForIntroOffer(r'prod_$3.99'),
        ).thenAnswer((_) async => true);

        final c = buildCubit();
        await c.load();
        expect(c.state.plan, PlusPlan.annual);
        expect(
          c.state.selectedTrialEligible,
          isFalse,
          reason: 'annual trial was used',
        );

        c.selectPlan(PlusPlan.monthly);
        expect(
          c.state.selectedTrialEligible,
          isTrue,
          reason: 'monthly is still eligible — must not inherit annual',
        );
        await c.close();
      },
    );
  });

  group('subscribe', () {
    setUp(() => stubOfferings(m: monthly, a: annual));

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'paid purchase → success with renewal date, no trial flag',
      setUp: () {
        when(
          () => billing.purchasePackage(any()),
        ).thenAnswer((_) async => _MockPurchaseResult());
        when(
          () => repository.fetchEntitlement(),
        ).thenAnswer((_) async => testPlusEntitlement);
      },
      build: buildCubit,
      act: (c) async {
        await c.load();
        await c.subscribe();
      },
      wait: const Duration(milliseconds: 50),
      verify: (c) {
        expect(c.state.status, PlusPaywallStatus.success);
        expect(c.state.expiryDateLabel, 'Dec 31, 2026');
        // Paid (not a trial) → success copy must not say "free trial".
        expect(c.state.successInTrial, isFalse);
      },
    );

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'trial purchase → success flagged in-trial with the trial-end date',
      setUp: () {
        when(
          () => billing.purchasePackage(any()),
        ).thenAnswer((_) async => _MockPurchaseResult());
        when(
          () => repository.fetchEntitlement(),
        ).thenAnswer((_) async => _trialEntitlement);
      },
      build: buildCubit,
      act: (c) async {
        await c.load();
        await c.subscribe();
      },
      wait: const Duration(milliseconds: 50),
      verify: (c) {
        expect(c.state.status, PlusPaywallStatus.success);
        expect(c.state.successInTrial, isTrue);
        expect(c.state.expiryDateLabel, 'Jun 18, 2026');
      },
    );

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'cancelled purchase returns silently to loaded (no error)',
      setUp: () {
        when(() => billing.purchasePackage(any())).thenThrow(
          const BillingException(
            code: 'purchaseCancelledError',
            message: 'cancelled',
            isUserCancelled: true,
          ),
        );
      },
      build: buildCubit,
      act: (c) async {
        await c.load();
        await c.subscribe();
      },
      verify: (c) => expect(c.state.status, PlusPaywallStatus.loaded),
    );

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'paymentPending goes to pending and never polls',
      setUp: () {
        when(() => billing.purchasePackage(any())).thenThrow(
          const BillingException(
            code: 'paymentPendingError',
            message: 'pending',
          ),
        );
      },
      build: buildCubit,
      act: (c) async {
        await c.load();
        await c.subscribe();
      },
      verify: (c) {
        expect(c.state.status, PlusPaywallStatus.pending);
        verifyNever(() => repository.fetchEntitlement());
      },
    );

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'already-purchased → failed(alreadyPurchased)',
      setUp: () {
        when(() => billing.purchasePackage(any())).thenThrow(
          const BillingException(
            code: 'productAlreadyPurchasedError',
            message: 'owned',
          ),
        );
      },
      build: buildCubit,
      act: (c) async {
        await c.load();
        await c.subscribe();
      },
      verify: (c) {
        expect(c.state.status, PlusPaywallStatus.failed);
        expect(c.state.failureKind, PlusFailureKind.alreadyPurchased);
      },
    );

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'poll exceeds cap without has_plus → timeout',
      setUp: () {
        when(
          () => billing.purchasePackage(any()),
        ).thenAnswer((_) async => _MockPurchaseResult());
        when(
          () => repository.fetchEntitlement(),
        ).thenAnswer((_) async => _freeEntitlement);
      },
      build: buildCubit,
      act: (c) async {
        await c.load();
        await c.subscribe();
      },
      wait: const Duration(milliseconds: 50),
      verify: (c) => expect(c.state.status, PlusPaywallStatus.timeout),
    );
  });

  group('selectPlan', () {
    setUp(() => stubOfferings(m: monthly, a: annual));

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'switches the plan while loaded',
      build: buildCubit,
      act: (c) async {
        await c.load();
        c.selectPlan(PlusPlan.monthly);
      },
      verify: (c) => expect(c.state.plan, PlusPlan.monthly),
    );

    test('is ignored while a purchase is in flight', () async {
      final gate = Completer<PurchaseResult>();
      when(() => billing.purchasePackage(any())).thenAnswer((_) => gate.future);
      when(
        () => repository.fetchEntitlement(),
      ).thenAnswer((_) async => testPlusEntitlement);
      final cubit = buildCubit();
      await cubit.load();

      final pending = cubit.subscribe();
      expect(cubit.state.status, PlusPaywallStatus.purchasing);
      cubit.selectPlan(PlusPlan.monthly);
      expect(cubit.state.plan, PlusPlan.annual); // guarded — no switch

      gate.complete(_MockPurchaseResult());
      await pending;
      await Future<void>.delayed(const Duration(milliseconds: 50));
      await cubit.close();
    });

    // Regression: a failed attempt must leave the plan rows interactive so the
    // user can switch and retry. The retry must purchase the newly-picked plan.
    test('after a failure, switches the plan and retries with it', () async {
      var attempts = 0;
      when(() => billing.purchasePackage(any())).thenAnswer((_) async {
        attempts++;
        if (attempts == 1) {
          throw const BillingException(code: 'storeProblemError', message: 'x');
        }
        return _MockPurchaseResult();
      });
      when(
        () => repository.fetchEntitlement(),
      ).thenAnswer((_) async => testPlusEntitlement);
      final cubit = buildCubit();

      await cubit.load();
      await cubit.subscribe(); // annual → fails
      expect(cubit.state.status, PlusPaywallStatus.failed);

      cubit.selectPlan(PlusPlan.monthly); // must work in the failed state
      expect(cubit.state.plan, PlusPlan.monthly);

      await cubit.subscribe(); // retry
      await Future<void>.delayed(const Duration(milliseconds: 50));
      expect(cubit.state.status, PlusPaywallStatus.success);

      final captured = verify(
        () => billing.purchasePackage(captureAny()),
      ).captured;
      expect(captured.last, same(monthly)); // retried with the picked plan

      await cubit.close();
    });
  });

  group('restore', () {
    setUp(() => stubOfferings(m: monthly, a: annual));

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'no active entitlements → loaded with a benign notice (no poll)',
      setUp: () {
        when(
          () => billing.restorePurchases(),
        ).thenAnswer((_) async => _customerInfo(active: false));
      },
      build: buildCubit,
      act: (c) async {
        await c.load();
        await c.restore();
      },
      verify: (c) {
        expect(c.state.status, PlusPaywallStatus.loaded);
        expect(c.state.notice, 'No previous purchase to restore.');
        verifyNever(() => repository.fetchEntitlement());
      },
    );

    blocTest<PlusPaywallCubit, PlusPaywallState>(
      'active entitlements → polls server and resolves to success',
      setUp: () {
        when(
          () => billing.restorePurchases(),
        ).thenAnswer((_) async => _customerInfo(active: true));
        when(
          () => repository.fetchEntitlement(),
        ).thenAnswer((_) async => testPlusEntitlement);
      },
      build: buildCubit,
      act: (c) async {
        await c.load();
        await c.restore();
      },
      wait: const Duration(milliseconds: 50),
      verify: (c) => expect(c.state.status, PlusPaywallStatus.success),
    );
  });

  test('poll keeps going when fetchEntitlement throws transiently', () async {
    stubOfferings(m: monthly, a: annual);
    when(
      () => billing.purchasePackage(any()),
    ).thenAnswer((_) async => _MockPurchaseResult());
    var calls = 0;
    when(() => repository.fetchEntitlement()).thenAnswer((_) async {
      calls++;
      if (calls == 1) {
        throw const ApiException(code: 'NET', message: 'blip');
      }
      return testPlusEntitlement;
    });
    final cubit = buildCubit();
    await cubit.load();
    await cubit.subscribe();
    await Future<void>.delayed(const Duration(milliseconds: 50));
    expect(cubit.state.status, PlusPaywallStatus.success);
  });
}
