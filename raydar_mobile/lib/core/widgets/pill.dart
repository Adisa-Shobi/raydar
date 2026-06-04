import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// A tinted, fully-rounded label chip: a [backgroundColor] fill with [label]
/// and optional [leading]/[trailing] adornments (a status dot, an icon). Static
/// and non-interactive — for tappable selectors use [SelectorChip] instead.
class Pill extends StatelessWidget {
  const Pill({
    required this.label,
    required this.backgroundColor,
    this.labelStyle,
    this.leading,
    this.trailing,
    this.padding,
    super.key,
  });

  final String label;
  final Color backgroundColor;
  final TextStyle? labelStyle;
  final Widget? leading;
  final Widget? trailing;
  final EdgeInsetsGeometry? padding;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding:
          padding ??
          EdgeInsets.symmetric(
            horizontal: AppSpacing.md.w,
            vertical: AppSpacing.sm.h,
          ),
      decoration: BoxDecoration(
        color: backgroundColor,
        borderRadius: BorderRadius.circular(999),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (leading != null) ...[leading!, AppSpacing.horizontalSm],
          Flexible(
            child: Text(
              label,
              style: labelStyle,
              overflow: TextOverflow.ellipsis,
            ),
          ),
          if (trailing != null) ...[AppSpacing.horizontalXs, trailing!],
        ],
      ),
    );
  }
}
