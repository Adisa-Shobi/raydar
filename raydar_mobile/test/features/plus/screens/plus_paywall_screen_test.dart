import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/features/plus/screens/plus_paywall_screen.dart';

void main() {
  tearDown(sl.reset);

  testWidgets('showPlusPaywall opens nothing when the paywall flag is off', (
    tester,
  ) async {
    sl.registerSingleton<FeatureFlagsService>(
      FeatureFlagsService(overrides: {Flag.plusPaywall.key: false}),
    );

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: Builder(
            builder: (context) => ElevatedButton(
              onPressed: () => showPlusPaywall(context),
              child: const Text('open'),
            ),
          ),
        ),
      ),
    );

    await tester.tap(find.text('open'));
    await tester.pumpAndSettle();

    expect(find.byType(PlusPaywallScreen), findsNothing);
  });
}
