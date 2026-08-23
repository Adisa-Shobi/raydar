import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/plus/widgets/paywall_hero.dart';

void main() {
  Future<void> pump(WidgetTester tester, String? contextLine) {
    return tester.pumpWidget(
      ScreenUtilInit(
        designSize: const Size(390, 844),
        builder: (context, child) => MaterialApp(
          home: Scaffold(body: PaywallHero(contextLine: contextLine)),
        ),
      ),
    );
  }

  testWidgets('shows no pill when contextLine is omitted', (tester) async {
    await pump(tester, null);
    expect(find.byType(Pill), findsNothing);
  });

  testWidgets('shows the pill with contextLine text when provided', (
    tester,
  ) async {
    await pump(tester, 'Your trial ends soon');
    expect(find.byType(Pill), findsOneWidget);
    expect(find.text('Your trial ends soon'), findsOneWidget);
  });
}
