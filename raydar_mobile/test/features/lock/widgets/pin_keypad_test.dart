import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/features/lock/widgets/bio_glyph.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_keypad.dart';

void main() {
  Widget host(Widget child) {
    return ScreenUtilInit(
      designSize: const Size(390, 844),
      builder: (context, _) => MaterialApp(
        home: Scaffold(body: Center(child: child)),
      ),
    );
  }

  testWidgets('biometric key is hidden when onBiometric is null (PIN setup)', (
    tester,
  ) async {
    await tester.pumpWidget(host(PinKeypad(onDigit: (_) {}, onDelete: () {})));
    await tester.pumpAndSettle();
    expect(find.byType(BioGlyph, skipOffstage: false), findsNothing);
  });

  testWidgets(
    'biometric key is rendered when onBiometric is provided (PIN unlock)',
    (tester) async {
      await tester.pumpWidget(
        host(
          PinKeypad(
            onDigit: (_) {},
            onDelete: () {},
            onBiometric: () {},
            bioKind: BioGlyphKind.fingerprint,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byType(BioGlyph, skipOffstage: false), findsOneWidget);
    },
  );
}
