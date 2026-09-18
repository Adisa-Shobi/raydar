import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// Floating bottom navigation bar shared across tabbed screens.
///
/// Used as the shell for [StatefulShellRoute.indexedStack] so each tab
/// preserves its own widget tree and navigation stack.
class BottomNavBar extends StatelessWidget {
  const BottomNavBar({required this.navigationShell, super.key});

  final StatefulNavigationShell navigationShell;

  /// Padding to add below scrollable content so the nav bar doesn't overlap.
  static const double navBarClearance = 120;

  @override
  Widget build(BuildContext context) {
    final bottomPadding = MediaQuery.of(context).padding.bottom;
    final showBudget = sl<FeatureFlagsService>().isEnabled(Flag.budget);

    return Scaffold(
      body: navigationShell,
      extendBody: true,
      // The FAB hangs off this Scaffold, not the screen's, so `endFloat` lifts
      // it off the real laid-out height of the bar below.
      floatingActionButtonLocation: FloatingActionButtonLocation.endFloat,
      floatingActionButton: navigationShell.currentIndex == 0
          ? FloatingActionButton(
              onPressed: () => context.push(Routes.logSpendPath),
              backgroundColor: context.colorScheme.primary,
              foregroundColor: context.colorScheme.onPrimary,
              elevation: 0,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(AppSpacing.lg),
              ),
              child: const Icon(Icons.add),
            )
          : null,
      bottomNavigationBar: Padding(
        padding: EdgeInsets.only(
          left: AppSpacing.lg.w,
          right: AppSpacing.lg.w,
          bottom: bottomPadding + AppSpacing.md.h,
        ),
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: context.colorScheme.surfaceContainerLowest.withValues(
              alpha: 0.9,
            ),
            borderRadius: BorderRadius.circular(AppSpacing.xxl),
            boxShadow: [
              BoxShadow(
                offset: const Offset(0, 20),
                blurRadius: 40,
                color: context.colorScheme.onSurface.withValues(alpha: 0.06),
              ),
            ],
          ),
          child: ClipRRect(
            borderRadius: BorderRadius.circular(AppSpacing.xxl),
            child: BackdropFilter(
              filter: ColorFilter.mode(
                context.colorScheme.surfaceContainerLowest.withValues(
                  alpha: 0.1,
                ),
                BlendMode.srcOver,
              ),
              child: Padding(
                padding: EdgeInsets.symmetric(vertical: AppSpacing.lg.h),
                child: Row(
                  children: [
                    Expanded(
                      child: _NavItem(
                        activeIcon: Icons.home_rounded,
                        inactiveIcon: Icons.home_outlined,
                        label: 'Home',
                        isActive: navigationShell.currentIndex == 0,
                        onTap: () => navigationShell.goBranch(
                          0,
                          initialLocation: navigationShell.currentIndex == 0,
                        ),
                      ),
                    ),
                    if (showBudget)
                      Expanded(
                        child: _NavItem(
                          activeIcon: Icons.account_balance_wallet_rounded,
                          inactiveIcon: Icons.account_balance_wallet_outlined,
                          label: 'Spending',
                          isActive: navigationShell.currentIndex == 1,
                          onTap: () => navigationShell.goBranch(
                            1,
                            initialLocation: navigationShell.currentIndex == 1,
                          ),
                        ),
                      ),
                    Expanded(
                      child: _NavItem(
                        activeIcon: Icons.grid_view_rounded,
                        inactiveIcon: Icons.grid_view_outlined,
                        label: 'More',
                        isActive: navigationShell.currentIndex == 2,
                        onTap: () => navigationShell.goBranch(
                          2,
                          initialLocation: navigationShell.currentIndex == 2,
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _NavItem extends StatelessWidget {
  const _NavItem({
    required this.activeIcon,
    required this.inactiveIcon,
    required this.label,
    required this.isActive,
    required this.onTap,
  });

  final IconData activeIcon;
  final IconData inactiveIcon;
  final String label;
  final bool isActive;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final color = isActive
        ? context.colorScheme.primary
        : context.colorScheme.onSurfaceVariant;

    return GestureDetector(
      onTap: onTap,
      behavior: HitTestBehavior.opaque,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(isActive ? activeIcon : inactiveIcon, size: 26.r, color: color),
          AppSpacing.verticalXs,
          Text(
            label.toUpperCase(),
            style: TextStyle(
              fontSize: 10.sp,
              fontWeight: FontWeight.w700,
              letterSpacing: 0.8,
              color: color,
            ),
          ),
        ],
      ),
    );
  }
}
