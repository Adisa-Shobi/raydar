import 'dart:async';

import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:purchases_flutter/purchases_flutter.dart';
import 'package:raydar_mobile/core/billing/entitlement_cubit.dart';
import 'package:raydar_mobile/core/billing/entitlement_state.dart';
import 'package:raydar_mobile/core/billing/plus_entitlement.dart';
import 'package:raydar_mobile/core/network/network.dart';

import '../../helpers/mocks.dart';

void main() {
  late MockBillingService billing;
  late MockBillingRepository repository;

  setUpAll(() {
    registerFallbackValue((CustomerInfo _) {});
  });

  setUp(() {
    billing = MockBillingService();
    repository = MockBillingRepository();
    when(() => billing.addCustomerInfoUpdateListener(any())).thenReturn(null);
    when(
      () => billing.removeCustomerInfoUpdateListener(any()),
    ).thenReturn(null);
  });

  EntitlementCubit build() =>
      EntitlementCubit(repository: repository, billing: billing);

  test('registers a RevenueCat CustomerInfo listener on construction', () {
    build();
    verify(() => billing.addCustomerInfoUpdateListener(any())).called(1);
  });

  test('initial state is free', () {
    expect(build().state.hasPlus, isFalse);
  });

  blocTest<EntitlementCubit, EntitlementState>(
    'refresh loads server-truth entitlement',
    setUp: () => when(
      () => repository.fetchEntitlement(),
    ).thenAnswer((_) async => testPlusEntitlement),
    build: build,
    act: (c) => c.refresh(),
    verify: (c) => expect(c.state.hasPlus, isTrue),
  );

  blocTest<EntitlementCubit, EntitlementState>(
    'refresh keeps last value and does not throw on ApiException',
    setUp: () => when(
      () => repository.fetchEntitlement(),
    ).thenThrow(const ApiException(code: 'NET', message: 'offline')),
    build: build,
    act: (c) => c.refresh(),
    verify: (c) => expect(c.state.hasPlus, isFalse),
  );

  blocTest<EntitlementCubit, EntitlementState>(
    'clear resets to free on sign-out',
    setUp: () => when(
      () => repository.fetchEntitlement(),
    ).thenAnswer((_) async => testPlusEntitlement),
    build: build,
    act: (c) async {
      await c.refresh();
      c.clear();
    },
    verify: (c) => expect(c.state.hasPlus, isFalse),
  );

  test('overlapping refreshes share a single in-flight fetch', () async {
    final gate = Completer<PlusEntitlement>();
    when(() => repository.fetchEntitlement()).thenAnswer((_) => gate.future);
    final cubit = build();

    final first = cubit.refresh();
    final second = cubit.refresh();
    gate.complete(testPlusEntitlement);
    await Future.wait([first, second]);

    verify(() => repository.fetchEntitlement()).called(1);
    expect(cubit.state.hasPlus, isTrue);

    // Guard resets once settled — a later refresh fetches again.
    await cubit.refresh();
    verify(() => repository.fetchEntitlement()).called(1);

    await cubit.close();
  });

  test('close removes the CustomerInfo listener', () async {
    final cubit = build();
    await cubit.close();
    verify(() => billing.removeCustomerInfoUpdateListener(any())).called(1);
  });
}
