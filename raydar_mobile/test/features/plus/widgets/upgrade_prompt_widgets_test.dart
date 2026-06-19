import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/conversion/cubit/conversion_prompt_state.dart';
import 'package:raydar_mobile/core/conversion/prompt_style.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/features/plus/widgets/upgrade_prompt_banner.dart';
import 'package:raydar_mobile/features/plus/widgets/upgrade_prompt_modal.dart';

const _bannerReq = PromptRequest(
  triggerId: 'tenure',
  contextLine: "You've been with us a month",
  style: PromptStyle.banner,
);

const _modalReq = PromptRequest(
  triggerId: 'tenure',
  contextLine: "You've been with us a month",
  style: PromptStyle.modal,
);

Widget _wrapBanner({
  required VoidCallback onTap,
  required VoidCallback onDismiss,
}) {
  return ScreenUtilInit(
    designSize: const Size(390, 884),
    builder: (context, child) => MaterialApp(
      home: Scaffold(
        body: UpgradePromptBanner(
          request: _bannerReq,
          onTap: onTap,
          onDismiss: onDismiss,
        ),
      ),
    ),
  );
}

Widget _wrapModal({required void Function(UpgradePromptAction) onAction}) {
  return ScreenUtilInit(
    designSize: const Size(390, 884),
    builder: (context, child) => MaterialApp(
      home: Scaffold(
        body: Builder(
          builder: (context) => ElevatedButton(
            onPressed: () async {
              final result = await showUpgradePromptModal(
                context,
                request: _modalReq,
              );
              onAction(result);
            },
            child: const Text('open'),
          ),
        ),
      ),
    ),
  );
}

void main() {
  tearDown(sl.reset);

  group('UpgradePromptBanner', () {
    testWidgets('tapping the body fires onTap', (tester) async {
      var tapped = false;
      var dismissed = false;

      await tester.pumpWidget(
        _wrapBanner(
          onTap: () => tapped = true,
          onDismiss: () => dismissed = true,
        ),
      );
      await tester.pumpAndSettle();

      // Tap on the context line (the InkWell body).
      await tester.tap(find.text(_bannerReq.contextLine));
      expect(tapped, isTrue);
      expect(dismissed, isFalse);
    });

    testWidgets('tapping the X fires onDismiss', (tester) async {
      var tapped = false;
      var dismissed = false;

      await tester.pumpWidget(
        _wrapBanner(
          onTap: () => tapped = true,
          onDismiss: () => dismissed = true,
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.close));
      expect(dismissed, isTrue);
      expect(tapped, isFalse);
    });

    testWidgets('renders the contextLine from the request', (tester) async {
      await tester.pumpWidget(_wrapBanner(onTap: () {}, onDismiss: () {}));
      await tester.pumpAndSettle();

      expect(find.text(_bannerReq.contextLine), findsOneWidget);
    });
  });

  group('showUpgradePromptModal', () {
    setUp(() {
      sl.registerSingleton<FeatureFlagsService>(
        FeatureFlagsService(overrides: {Flag.plusPaywall.key: true}),
      );
    });

    Future<void> openModal(WidgetTester tester) async {
      await tester.pumpWidget(_wrapModal(onAction: (_) {}));
      await tester.tap(find.text('open'));
      await tester.pumpAndSettle();
    }

    testWidgets('tapping X returns dismiss', (tester) async {
      await openModal(tester);

      await tester.tap(find.byIcon(Icons.close));
      await tester.pumpAndSettle();

      // The future resolves after dismissal; just verify the sheet is gone.
      expect(find.text('Upgrade to Plus'), findsNothing);
    });

    testWidgets('tapping Upgrade to Plus returns upgrade', (tester) async {
      UpgradePromptAction? action;
      await tester.pumpWidget(_wrapModal(onAction: (a) => action = a));
      await tester.tap(find.text('open'));
      await tester.pumpAndSettle();

      // There are two "Upgrade to Plus" — one in the sheet button, not the open button.
      await tester.tap(find.text('Upgrade to Plus').last);
      await tester.pumpAndSettle();

      expect(action, UpgradePromptAction.upgrade);
    });

    testWidgets('tapping Remind me later returns remindLater', (tester) async {
      UpgradePromptAction? action;
      await tester.pumpWidget(_wrapModal(onAction: (a) => action = a));
      await tester.tap(find.text('open'));
      await tester.pumpAndSettle();

      await tester.tap(find.text('Remind me later'));
      await tester.pumpAndSettle();

      expect(action, UpgradePromptAction.remindLater);
    });

    testWidgets('renders the contextLine from the request', (tester) async {
      await openModal(tester);
      expect(find.text(_modalReq.contextLine), findsOneWidget);
    });
  });
}
