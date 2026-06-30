import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';

/// Opaque cover shown while the app is `inactive` (e.g. the iOS app switcher)
/// so financial content never leaks into the OS snapshot. Mirrors the splash
/// end-state so the handoff between cover, splash, and lock feels continuous.
class LockPrivacyCover extends StatelessWidget {
  const LockPrivacyCover({super.key});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: context.colorScheme.surfaceContainerLowest,
      body: Stack(
        children: [
          Center(
            child: Image.asset(
              'assets/images/logo.png',
              width: 88.r,
              height: 88.r,
            ),
          ),
          Positioned(
            left: 0,
            right: 0,
            bottom: 56,
            child: Column(
              children: [
                Text(
                  'Raydar',
                  style: context.textTheme.titleLarge?.copyWith(
                    fontSize: 22.sp,
                    fontWeight: FontWeight.w700,
                    letterSpacing: -0.44,
                    height: 1.0,
                    color: context.colorScheme.primary,
                  ),
                ),
                SizedBox(height: 6.h),
                Text(
                  'Reclaim Your Finances'.toUpperCase(),
                  style: context.textTheme.labelSmall?.copyWith(
                    fontSize: 11.sp,
                    fontWeight: FontWeight.w400,
                    letterSpacing: 2.0,
                    color: context.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
