import 'package:bloc_test/bloc_test.dart';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/features/plus/widgets/trial_banner.dart';

class _MockEntitlementCubit extends MockCubit<EntitlementState>
    implements EntitlementCubit {}

PlusEntitlement _ent({
  bool hasPlus = false,
  bool inTrial = false,
  String status = '',
  String source = '',
  DateTime? trialStartedAt,
  DateTime? trialEndsAt,
  DateTime? expiresAt,
}) => PlusEntitlement(
  hasPlus: hasPlus,
  inTrial: inTrial,
  status: status,
  source: source,
  trialStartedAt: trialStartedAt,
  trialEndsAt: trialEndsAt,
  expiresAt: expiresAt,
);

void main() {
  group('resolveTrialBanner', () {
    test('hidden when entitlement is null', () {
      expect(resolveTrialBanner(null), TrialBannerMode.hidden);
    });

    test('active while in trial', () {
      final e = _ent(hasPlus: true, inTrial: true, source: 'paid');
      expect(resolveTrialBanner(e), TrialBannerMode.active);
    });

    test('hidden for a paid member not in trial', () {
      final e = _ent(hasPlus: true, source: 'paid', status: 'active');
      expect(resolveTrialBanner(e), TrialBannerMode.hidden);
    });

    test('hidden for a free user', () {
      expect(resolveTrialBanner(_ent()), TrialBannerMode.hidden);
    });
  });

  group('TrialBanner widget', () {
    late _MockEntitlementCubit cubit;

    setUp(() {
      cubit = _MockEntitlementCubit();
    });

    tearDown(sl.reset);

    void seedFlag({required bool enabled}) {
      sl.registerSingleton<FeatureFlagsService>(
        FeatureFlagsService(overrides: {Flag.plusPaywall.key: enabled}),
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
          child: const Scaffold(body: TrialBanner()),
        ),
      ),
    );

    testWidgets('shows day countdown during an active trial', (tester) async {
      seedFlag(enabled: true);
      seedEntitlement(
        _ent(
          hasPlus: true,
          inTrial: true,
          source: 'paid',
          status: 'active',
          trialEndsAt: DateTime.now().add(const Duration(days: 3)),
        ),
      );

      await tester.pumpWidget(host());

      expect(find.text('3 days left in your Plus trial'), findsOneWidget);
    });

    testWidgets('flips to last-day copy in the final 24h', (tester) async {
      seedFlag(enabled: true);
      seedEntitlement(
        _ent(
          hasPlus: true,
          inTrial: true,
          source: 'paid',
          status: 'active',
          trialEndsAt: DateTime.now().add(const Duration(days: 1)),
        ),
      );

      await tester.pumpWidget(host());

      expect(find.text('Last day of your Plus trial'), findsOneWidget);
    });

    testWidgets('derives the ring denominator from the trial span', (
      tester,
    ) async {
      seedFlag(enabled: true);
      final now = DateTime.now();
      seedEntitlement(
        _ent(
          hasPlus: true,
          inTrial: true,
          source: 'paid',
          status: 'active',
          // 7-day trial, 3 days elapsed → ~4 days left over a 7-day ring.
          trialStartedAt: now.subtract(const Duration(days: 3)),
          trialEndsAt: now.add(const Duration(days: 4)),
        ),
      );

      await tester.pumpWidget(host());

      final ring = tester.widget<CircularProgressIndicator>(
        find.byType(CircularProgressIndicator),
      );
      // 4 of 7 days remain.
      expect(ring.value, closeTo(4 / 7, 0.001));
    });

    testWidgets('renders nothing for an active trial with no end date', (
      tester,
    ) async {
      seedFlag(enabled: true);
      seedEntitlement(_ent(hasPlus: true, inTrial: true, source: 'paid'));

      await tester.pumpWidget(host());

      // Data inconsistency: don't fabricate a countdown.
      expect(find.textContaining('Plus trial'), findsNothing);
    });

    testWidgets('renders nothing for a paid member not in trial', (
      tester,
    ) async {
      seedFlag(enabled: true);
      seedEntitlement(_ent(hasPlus: true, source: 'paid', status: 'active'));

      await tester.pumpWidget(host());

      expect(find.textContaining('Plus trial'), findsNothing);
    });

    testWidgets('renders nothing when the paywall flag is off', (tester) async {
      seedFlag(enabled: false);
      seedEntitlement(
        _ent(
          hasPlus: true,
          inTrial: true,
          source: 'paid',
          status: 'active',
          trialEndsAt: DateTime.now().add(const Duration(days: 3)),
        ),
      );

      await tester.pumpWidget(host());

      expect(find.textContaining('Plus trial'), findsNothing);
    });
  });
}
