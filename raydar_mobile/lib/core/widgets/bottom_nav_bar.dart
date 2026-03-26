import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// Bottom navigation bar shared across tabbed screens.
class BottomNavBar extends StatelessWidget {
  const BottomNavBar({required this.currentIndex, super.key});

  final int currentIndex;

  /// Padding to add below scrollable content so the nav bar doesn't overlap.
  static const double navBarClearance = 100;

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerLowest.withValues(
          alpha: 0.9,
        ),
        border: Border(
          top: BorderSide(
            color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
          ),
        ),
      ),
      padding: EdgeInsets.only(
        left: AppSpacing.huge.w,
        right: AppSpacing.huge.w,
        top: AppSpacing.md.h,
        bottom: MediaQuery.of(context).padding.bottom + AppSpacing.sm.h,
      ),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.spaceBetween,
        children: [
          _NavItem(
            icon: Icons.home_rounded,
            label: 'Home',
            isActive: currentIndex == 0,
            onTap: () {
              if (currentIndex != 0) context.go(Routes.home);
            },
          ),
          _NavItem(
            icon: Icons.person_outline_rounded,
            label: 'Me',
            isActive: currentIndex == 1,
            onTap: () {
              if (currentIndex != 1) context.push(Routes.settings);
            },
          ),
        ],
      ),
    );
  }
}

class _NavItem extends StatelessWidget {
  const _NavItem({
    required this.icon,
    required this.label,
    required this.isActive,
    required this.onTap,
  });

  final IconData icon;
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
          Icon(icon, size: 26.r, color: color),
          SizedBox(height: 4.h),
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
