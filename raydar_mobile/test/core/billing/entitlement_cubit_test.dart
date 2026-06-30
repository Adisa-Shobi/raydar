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

  // Stubs fetchEntitlement to return/throw each answer in order, one per call.
  void answerInSequence(List<Future<PlusEntitlement> Function()> answers) {
    when(
      () => repository.fetchEntitlement(),
    ).thenAnswer((_) => answers.removeAt(0)());
  }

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

  test('a refresh in flight at sign-out cannot re-emit after clear', () async {
    // Login refresh is still fetching the previous user when they log out.
    final gate = Completer<PlusEntitlement>();
    when(() => repository.fetchEntitlement()).thenAnswer((_) => gate.future);
    final cubit = build();

    final pending = cubit.refresh(); // user A fetch in flight
    cubit.clear(); // sign-out clears state and ends the session
    gate.complete(testPlusEntitlement); // A's request resolves late
    await pending;

    // The stale result must not overwrite the cleared (free) state.
    expect(cubit.state.hasPlus, isFalse);
    await cubit.close();
  });

  test('a new session does not coalesce onto the prior session fetch', () async {
    // User A's fetch is slow and still in flight across an account switch.
    final aGate = Completer<PlusEntitlement>();
    final bGate = Completer<PlusEntitlement>();
    final answers = <Completer<PlusEntitlement>>[aGate, bGate];
    when(
      () => repository.fetchEntitlement(),
    ).thenAnswer((_) => answers.removeAt(0).future);
    final cubit = build();

    unawaited(cubit.refresh()); // user A fetch in flight
    cubit.clear(); // logout
    final bRefresh = cubit.refresh(); // user B logs in → must fetch fresh

    // B resolves to a free account; A (the wrong user) resolves to Plus after.
    bGate.complete(const PlusEntitlement(hasPlus: false));
    await bRefresh;
    aGate.complete(testPlusEntitlement);
    await Future<void>.delayed(Duration.zero);

    // B triggered its own fetch (2 total) and A's late result never leaks in.
    verify(() => repository.fetchEntitlement()).called(2);
    expect(cubit.state.hasPlus, isFalse);
    await cubit.close();
  });

  test('a 404 (Plus gate off) downgrades a stale Plus state to free', () async {
    answerInSequence([
      () async => testPlusEntitlement,
      () async => throw const NotFoundException(message: 'not found'),
    ]);
    final cubit = build();

    await cubit.refresh();
    expect(cubit.state.hasPlus, isTrue);

    await cubit.refresh(); // gate flipped off → definitive free
    expect(cubit.state.hasPlus, isFalse);
    await cubit.close();
  });

  test('a transient ApiException keeps the prior Plus state', () async {
    answerInSequence([
      () async => testPlusEntitlement,
      () async => throw const ApiException(code: 'NET', message: 'offline'),
    ]);
    final cubit = build();

    await cubit.refresh();
    await cubit.refresh(); // blip → keep last known
    expect(cubit.state.hasPlus, isTrue);
    await cubit.close();
  });

  test('close removes the CustomerInfo listener', () async {
    final cubit = build();
    await cubit.close();
    verify(() => billing.removeCustomerInfoUpdateListener(any())).called(1);
  });
}
