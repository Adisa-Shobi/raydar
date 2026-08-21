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
  const AppCard({
    required this.child,
    this.padding,
    this.borderRadius,
    this.border,
    super.key,
  });

  final Widget child;

  /// Defaults to `AppSpacing.xl` on both axes — the standard card padding.
  final EdgeInsetsGeometry? padding;

  /// Defaults to 16.r. Override for a tighter card (e.g. a list row).
  final BorderRadiusGeometry? borderRadius;

  /// Defaults to the ghost border (outlineVariant @ 15%). Override for a
  /// stateful edge, e.g. an accent border when a row is selected.
  final BoxBorder? border;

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
        borderRadius: borderRadius ?? BorderRadius.circular(16.r),
        border:
            border ??
            Border.all(
              color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
            ),
      ),
      child: child,
    );
  }
}
