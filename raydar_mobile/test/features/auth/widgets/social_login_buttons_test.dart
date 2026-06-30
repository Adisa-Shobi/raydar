import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_theme.dart';
import 'package:raydar_mobile/features/auth/widgets/social_login_buttons.dart';

void main() {
  Widget buildWidget({
    required void Function(SocialProvider) onSocialPressed,
    bool isLoading = false,
  }) {
    return ScreenUtilInit(
      designSize: const Size(393, 852),
      builder: (context, _) => MaterialApp(
        theme: AppTheme.light,
        home: Scaffold(
          body: SocialLoginButtons(
            onSocialPressed: onSocialPressed,
            isLoading: isLoading,
          ),
        ),
      ),
    );
  }

  group('SocialLoginButtons', () {
    testWidgets('renders Google button and not Apple button on Android', (
      WidgetTester tester,
    ) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.android;

      await tester.pumpWidget(buildWidget(onSocialPressed: (_) {}));

      expect(find.byType(Image), findsOneWidget); // Google logo
      expect(find.byIcon(Icons.apple), findsNothing);

      debugDefaultTargetPlatformOverride = null;
    });

    testWidgets('renders both Google and Apple buttons on iOS', (
      WidgetTester tester,
    ) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.iOS;

      await tester.pumpWidget(buildWidget(onSocialPressed: (_) {}));

      expect(find.byType(Image), findsOneWidget); // Google logo
      expect(find.byIcon(Icons.apple), findsOneWidget);

      debugDefaultTargetPlatformOverride = null;
    });

    testWidgets(
      'calls onSocialPressed with correct provider when buttons are pressed',
      (WidgetTester tester) async {
        debugDefaultTargetPlatformOverride = TargetPlatform.iOS;

        SocialProvider? pressedProvider;
        await tester.pumpWidget(
          buildWidget(
            onSocialPressed: (provider) {
              pressedProvider = provider;
            },
          ),
        );

        // Tap Google
        await tester.tap(find.byType(Image));
        await tester.pumpAndSettle();
        expect(pressedProvider, SocialProvider.google);

        // Reset
        pressedProvider = null;

        // Tap Apple
        await tester.tap(find.byIcon(Icons.apple));
        await tester.pumpAndSettle();
        expect(pressedProvider, SocialProvider.apple);

        debugDefaultTargetPlatformOverride = null;
      },
    );

    testWidgets('disables both buttons when isLoading is true', (
      WidgetTester tester,
    ) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.iOS;

      bool isPressed = false;
      await tester.pumpWidget(
        buildWidget(
          onSocialPressed: (_) {
            isPressed = true;
          },
          isLoading: true,
        ),
      );

      // Find all OutlinedButtons
      final buttons = tester.widgetList<OutlinedButton>(
        find.byType(OutlinedButton),
      );
      expect(buttons.length, 2);

      // Ensure both are disabled
      for (final button in buttons) {
        expect(button.onPressed, isNull);
      }

      // Try tapping Google
      await tester.tap(find.byType(Image));
      await tester.pumpAndSettle();
      expect(isPressed, isFalse);

      // Try tapping Apple
      await tester.tap(find.byIcon(Icons.apple));
      await tester.pumpAndSettle();
      expect(isPressed, isFalse);

      debugDefaultTargetPlatformOverride = null;
    });
  });
}
