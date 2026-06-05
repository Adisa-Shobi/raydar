import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:purchases_flutter/purchases_flutter.dart';
import 'package:raydar_mobile/features/plus/cubit/plus_paywall_state.dart';
import 'package:raydar_mobile/features/plus/widgets/plan_selector.dart';
import 'package:raydar_mobile/features/plus/widgets/plus_feature_list.dart';

class _MockPackage extends Mock implements Package {}

class _MockStoreProduct extends Mock implements StoreProduct {}

Package _pkg(String priceString) {
  final product = _MockStoreProduct();
  when(() => product.priceString).thenReturn(priceString);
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
    testWidgets('renders exactly the features passed in (3)', (tester) async {
      await tester.pumpWidget(
        _host(PlusFeatureList(features: plusFeatures.take(3).toList())),
      );
      expect(find.text('AI auto-categorization'), findsOneWidget);
      expect(find.text('Insights & forecasting'), findsOneWidget);
      // 4th feature must not render.
      expect(find.text('Custom categories'), findsNothing);
    });

    testWidgets('renders the full eight-feature set', (tester) async {
      await tester.pumpWidget(
        _host(const PlusFeatureList(features: plusFeatures)),
      );
      expect(find.text('Tax export pack'), findsOneWidget);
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
}
