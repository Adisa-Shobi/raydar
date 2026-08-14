import 'package:bloc_test/bloc_test.dart';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:purchases_flutter/purchases_flutter.dart';
import 'package:raydar_mobile/features/plus/cubit/plus_paywall_cubit.dart';
import 'package:raydar_mobile/features/plus/cubit/plus_paywall_state.dart';
import 'package:raydar_mobile/features/plus/widgets/offer_body.dart';
import 'package:raydar_mobile/features/plus/widgets/plan_selector.dart';
import 'package:raydar_mobile/features/plus/widgets/plus_feature_list.dart';

class _MockPackage extends Mock implements Package {}

class _MockStoreProduct extends Mock implements StoreProduct {}

class _MockPaywallCubit extends MockCubit<PlusPaywallState>
    implements PlusPaywallCubit {}

Package _pkg(String priceString) {
  final product = _MockStoreProduct();
  when(() => product.priceString).thenReturn(priceString);
  final pkg = _MockPackage();
  when(() => pkg.storeProduct).thenReturn(product);
  return pkg;
}

Package _pkgWithIntro({
  required String id,
  required String priceString,
  double price = 29,
  IntroductoryPrice? intro,
}) {
  final product = _MockStoreProduct();
  when(() => product.identifier).thenReturn(id);
  when(() => product.price).thenReturn(price);
  when(() => product.priceString).thenReturn(priceString);
  when(() => product.introductoryPrice).thenReturn(intro);
  final pkg = _MockPackage();
  when(() => pkg.storeProduct).thenReturn(product);
  return pkg;
}

Widget _host(Widget child) => ScreenUtilInit(
  designSize: const Size(390, 844),
  builder: (context, _) => MaterialApp(
    home: Scaffold(body: SingleChildScrollView(child: child)),
  ),
);

void main() {
  group('PlusFeatureList', () {
    testWidgets('renders exactly the features passed in (1)', (tester) async {
      await tester.pumpWidget(
        _host(PlusFeatureList(features: plusFeatures.take(1).toList())),
      );
      expect(find.text('AI auto-categorization'), findsOneWidget);
      // 2nd feature must not render.
      expect(find.text('Auto parsing'), findsNothing);
    });

    testWidgets('renders the full feature set', (tester) async {
      await tester.pumpWidget(
        _host(const PlusFeatureList(features: plusFeatures)),
      );
      expect(plusFeatures.length, 3);
      expect(find.text('AI auto-categorization'), findsOneWidget);
      expect(find.text('Auto parsing'), findsOneWidget);
      expect(find.text('Spending alerts'), findsOneWidget);
    });
  });

  group('PlanSelector', () {
    testWidgets('shows the savings badge and switches plan on tap', (
      tester,
    ) async {
      PlusPlan? picked;
      await tester.pumpWidget(
        _host(
          PlanSelector(
            monthly: _pkg(r'$3.99'),
            annual: _pkg(r'$29.00'),
            selected: PlusPlan.annual,
            savingsPercent: 39,
            onSelect: (p) => picked = p,
          ),
        ),
      );

      expect(find.text('Save 39%'), findsOneWidget);
      expect(find.text(r'$29.00'), findsOneWidget);

      await tester.tap(find.text('Monthly'));
      expect(picked, PlusPlan.monthly);
    });
  });

  group('PaywallOfferBody — trial display', () {
    // P14D free trial on the selected annual plan.
    const freeIntro = IntroductoryPrice(
      0,
      'Free',
      'P14D',
      1,
      PeriodUnit.day,
      14,
    );

    Widget hostBody(PlusPaywallState state) {
      final cubit = _MockPaywallCubit();
      whenListen(
        cubit,
        const Stream<PlusPaywallState>.empty(),
        initialState: state,
      );
      return ScreenUtilInit(
        designSize: const Size(390, 844),
        builder: (context, _) => MaterialApp(
          home: BlocProvider<PlusPaywallCubit>.value(
            value: cubit,
            child: Scaffold(body: PaywallOfferBody(state: state)),
          ),
        ),
      );
    }

    PlusPaywallState loaded({required bool eligible}) {
      final annual = _pkgWithIntro(
        id: 'plus_annual',
        priceString: r'$29.00',
        intro: freeIntro,
      );
      return PlusPaywallState(
        status: PlusPaywallStatus.loaded,
        plan: PlusPlan.annual,
        annualPackage: annual,
        trialEligibility: {'plus_annual': eligible},
      );
    }

    testWidgets('shows the free-trial CTA and note when eligible', (
      tester,
    ) async {
      await tester.pumpWidget(hostBody(loaded(eligible: true)));

      expect(find.text('Start 14-day free trial'), findsOneWidget);
      // TrialNote-specific copy (the CTA also contains "free trial").
      expect(find.textContaining('nothing charged today'), findsOneWidget);
    });

    testWidgets('falls back to Subscribe now when ineligible', (tester) async {
      await tester.pumpWidget(hostBody(loaded(eligible: false)));

      expect(find.text('Subscribe now'), findsOneWidget);
      expect(find.textContaining('free trial'), findsNothing);
      expect(find.textContaining('nothing charged today'), findsNothing);
    });
  });
}
