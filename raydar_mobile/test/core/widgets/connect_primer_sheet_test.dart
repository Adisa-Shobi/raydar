import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/analytics/analytics_events.dart';
import 'package:raydar_mobile/core/analytics/analytics_service.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/models/email_provider.dart';
import 'package:raydar_mobile/core/widgets/connect_primer_sheet.dart';

import '../../helpers/mocks.dart';

const googleProvider = EmailProvider(
  code: 'google',
  name: 'Gmail',
  logoUrl: '',
  available: true,
  oauthProvider: 'google',
);

const outlookProvider = EmailProvider(
  code: 'outlook',
  name: 'Outlook',
  logoUrl: '',
  available: true,
  oauthProvider: 'outlook',
);

Widget wrap(EmailProvider provider, ValueChanged<bool> onResult) {
  return ScreenUtilInit(
    designSize: const Size(390, 884),
    builder: (context, child) => MaterialApp(
      home: Scaffold(
        body: Builder(
          builder: (context) => ElevatedButton(
            onPressed: () async {
              onResult(await maybeShowConnectPrimer(context, provider));
            },
            child: const Text('connect'),
          ),
        ),
      ),
    ),
  );
}

void main() {
  late MockAnalyticsService mockAnalyticsService;

  setUp(() {
    mockAnalyticsService = MockAnalyticsService();
    sl.registerSingleton<AnalyticsService>(mockAnalyticsService);
    when(
      () => mockAnalyticsService.track(any(), any()),
    ).thenAnswer((_) async {});
  });

  tearDown(sl.reset);

  testWidgets(
    'Google provider: shows the primer, proceeds only after Continue to Google',
    (tester) async {
      bool? result;
      await tester.pumpWidget(wrap(googleProvider, (r) => result = r));

      await tester.tap(find.text('connect'));
      await tester.pumpAndSettle();

      expect(find.text('Continue to Google'), findsOneWidget);
      expect(result, isNull);

      await tester.tap(find.text('Continue to Google'));
      await tester.pumpAndSettle();

      expect(result, isTrue);
      verify(
        () => mockAnalyticsService.track(
          AnalyticsEvents.connectPrimerShown,
          any(),
        ),
      ).called(1);
      verify(
        () => mockAnalyticsService.track(
          AnalyticsEvents.connectPrimerContinued,
          any(),
        ),
      ).called(1);
    },
  );

  testWidgets('Google provider: tapping Not now does not proceed', (
    tester,
  ) async {
    bool? result;
    await tester.pumpWidget(wrap(googleProvider, (r) => result = r));

    await tester.tap(find.text('connect'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Not now'));
    await tester.pumpAndSettle();

    expect(result, isFalse);
    verify(
      () => mockAnalyticsService.track(
        AnalyticsEvents.connectPrimerDismissed,
        any(),
      ),
    ).called(1);
  });

  testWidgets('non-Google provider: skips the primer entirely', (tester) async {
    bool? result;
    await tester.pumpWidget(wrap(outlookProvider, (r) => result = r));

    await tester.tap(find.text('connect'));
    await tester.pumpAndSettle();

    expect(find.text('Continue to Google'), findsNothing);
    expect(result, isTrue);
    verifyNever(() => mockAnalyticsService.track(any(), any()));
  });
}
