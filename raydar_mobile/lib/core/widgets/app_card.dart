import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// The canonical content card: `surfaceContainerLowest` fill, 16 radius, and
/// the design system's ghost border (outlineVariant @ 15% — the only permitted
/// container edge; opaque borders and drop shadows are not). Depth comes from
/// tonal layering, not the edge.
///
/// Use this instead of hand-rolling the `BoxDecoration` on every screen.
class AppCard extends StatelessWidget {
  const AppCard({required this.child, this.padding, super.key});

  final Widget child;

  /// Defaults to `AppSpacing.xl` on both axes — the standard card padding.
  final EdgeInsetsGeometry? padding;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding:
          padding ??
          EdgeInsets.symmetric(
            horizontal: AppSpacing.xl.w,
            vertical: AppSpacing.xl.h,
          ),
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(16.r),
        border: Border.all(
          color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
        ),
      ),
      child: child,
    );
  }
}
