import 'package:bloc_test/bloc_test.dart';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/features/plus/widgets/frozen_ledger_banner.dart';

class _MockEntitlementCubit extends MockCubit<EntitlementState>
    implements EntitlementCubit {}

void main() {
  group('shouldFreezeLedger', () {
    test('false when enforcement is off', () {
      expect(shouldFreezeLedger(enforcementOn: false, hasPlus: false), false);
    });

    test('false when the user has Plus', () {
      expect(shouldFreezeLedger(enforcementOn: true, hasPlus: true), false);
    });

    test('true when enforcement is on and the user has no Plus', () {
      expect(shouldFreezeLedger(enforcementOn: true, hasPlus: false), true);
    });
  });

  group('FrozenLedgerBanner widget', () {
    late _MockEntitlementCubit cubit;

    setUp(() {
      cubit = _MockEntitlementCubit();
    });

    tearDown(sl.reset);

    void seedFlags({required bool paywall, required bool enforcement}) {
      sl.registerSingleton<FeatureFlagsService>(
        FeatureFlagsService(
          overrides: {
            Flag.plusPaywall.key: paywall,
            Flag.enforceTrialGate.key: enforcement,
          },
        ),
      );
    }

    void seedEntitlement(PlusEntitlement? e) {
      whenListen(
        cubit,
        const Stream<EntitlementState>.empty(),
        initialState: EntitlementState(entitlement: e),
      );
    }

    Widget host() => ScreenUtilInit(
      designSize: const Size(390, 844),
      builder: (context, _) => MaterialApp(
        home: BlocProvider<EntitlementCubit>.value(
          value: cubit,
          child: const Scaffold(body: FrozenLedgerBanner()),
        ),
      ),
    );

    testWidgets('shows the frozen-ledger card for a lapsed free user', (
      tester,
    ) async {
      seedFlags(paywall: true, enforcement: true);
      seedEntitlement(null);

      await tester.pumpWidget(host());

      expect(find.text('Your trial has ended'), findsOneWidget);
    });

    testWidgets('renders nothing when the user has Plus', (tester) async {
      seedFlags(paywall: true, enforcement: true);
      seedEntitlement(PlusEntitlement(hasPlus: true, source: 'paid'));

      await tester.pumpWidget(host());

      expect(find.text('Your trial has ended'), findsNothing);
    });

    testWidgets('renders nothing when enforcement is off', (tester) async {
      seedFlags(paywall: true, enforcement: false);
      seedEntitlement(null);

      await tester.pumpWidget(host());

      expect(find.text('Your trial has ended'), findsNothing);
    });

    testWidgets('renders nothing when the paywall flag is off', (tester) async {
      seedFlags(paywall: false, enforcement: true);
      seedEntitlement(null);

      await tester.pumpWidget(host());

      expect(find.text('Your trial has ended'), findsNothing);
    });
  });
}
