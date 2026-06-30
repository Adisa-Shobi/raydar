import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/analytics/analytics_service.dart';
import 'package:raydar_mobile/features/plus/screens/plus_paywall_screen.dart';
import '../../../helpers/mocks.dart';

void main() {
  tearDown(sl.reset);

  testWidgets('showPlusPaywall opens nothing when the paywall flag is off', (
    tester,
  ) async {
    sl.registerSingleton<FeatureFlagsService>(
      FeatureFlagsService(overrides: {Flag.plusPaywall.key: false}),
    );
    final mockAnalyticsService = MockAnalyticsService();
    sl.registerSingleton<AnalyticsService>(mockAnalyticsService);
    when(
      () => mockAnalyticsService.track(any(), any()),
    ).thenAnswer((_) async {});

    bool? result;
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: Builder(
            builder: (context) => ElevatedButton(
              onPressed: () async {
                result = await showPlusPaywall(context);
              },
              child: const Text('open'),
            ),
          ),
        ),
      ),
    );

    await tester.tap(find.text('open'));
    await tester.pumpAndSettle();

    expect(find.byType(PlusPaywallScreen), findsNothing);
    expect(result, isFalse);
  });
}
