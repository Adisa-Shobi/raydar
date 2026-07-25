import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/core/widgets/bottom_nav_bar.dart';

// Minimal three-branch shell mirroring app_router.dart's Home/Budget/More
// order, to guard the branch-index wiring in BottomNavBar (a reorder here
// bit us once with a stale index).
Widget _wrapShell() {
  final router = GoRouter(
    initialLocation: '/',
    routes: [
      StatefulShellRoute.indexedStack(
        builder: (context, state, shell) =>
            BottomNavBar(navigationShell: shell),
        branches: [
          StatefulShellBranch(
            routes: [
              GoRoute(path: '/', builder: (_, _) => const Text('HOME_SCREEN')),
            ],
          ),
          StatefulShellBranch(
            routes: [
              GoRoute(
                path: '/budget',
                builder: (_, _) => const Text('BUDGET_SCREEN'),
              ),
            ],
          ),
          StatefulShellBranch(
            routes: [
              GoRoute(
                path: '/more',
                builder: (_, _) => const Text('MORE_SCREEN'),
              ),
            ],
          ),
        ],
      ),
    ],
  );

  return ScreenUtilInit(
    designSize: const Size(390, 884),
    builder: (context, child) => MaterialApp.router(routerConfig: router),
  );
}

void main() {
  tearDown(sl.reset);

  void seedBudgetFlag({required bool enabled}) {
    sl.registerSingleton<FeatureFlagsService>(
      FeatureFlagsService(overrides: {Flag.budget.key: enabled}),
    );
  }

  testWidgets('tapping Spending shows the Budget branch', (tester) async {
    seedBudgetFlag(enabled: true);
    await tester.pumpWidget(_wrapShell());
    await tester.pumpAndSettle();

    expect(find.text('HOME_SCREEN'), findsOneWidget);
    expect(find.text('BUDGET_SCREEN'), findsNothing);

    await tester.tap(find.text('SPENDING'));
    await tester.pumpAndSettle();

    expect(find.text('BUDGET_SCREEN'), findsOneWidget);
  });

  testWidgets('tapping More shows the More branch', (tester) async {
    seedBudgetFlag(enabled: true);
    await tester.pumpWidget(_wrapShell());
    await tester.pumpAndSettle();

    await tester.tap(find.text('MORE'));
    await tester.pumpAndSettle();

    expect(find.text('MORE_SCREEN'), findsOneWidget);
    expect(find.text('BUDGET_SCREEN'), findsNothing);
  });

  testWidgets('hides the Spending tab when the budget flag is off', (
    tester,
  ) async {
    seedBudgetFlag(enabled: false);
    await tester.pumpWidget(_wrapShell());
    await tester.pumpAndSettle();

    expect(find.text('SPENDING'), findsNothing);
  });
}
