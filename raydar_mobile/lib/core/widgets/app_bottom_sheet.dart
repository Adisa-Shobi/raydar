import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';

/// The canonical modal-bottom-sheet shell: `surfaceContainerLowest` fill and
/// a rounded top edge. Pass this as the `builder` result to
/// `showModalBottomSheet` (with `backgroundColor: Colors.transparent,
/// isScrollControlled: true`).
///
/// [wrapSafeArea] defaults to true (the sheet's own content owns the bottom
/// inset). Set it false when the child manages its own safe-area padding
/// (e.g. a scrollable body with a pinned footer).
class AppBottomSheetShell extends StatelessWidget {
  const AppBottomSheetShell({
    required this.child,
    this.radius = 32,
    this.maxHeight,
    this.wrapSafeArea = true,
    super.key,
  });

  final Widget child;
  final double radius;
  final double? maxHeight;
  final bool wrapSafeArea;

  @override
  Widget build(BuildContext context) {
    return Container(
      constraints: maxHeight != null
          ? BoxConstraints(maxHeight: maxHeight!)
          : null,
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerLowest,
        borderRadius: BorderRadius.vertical(top: Radius.circular(radius.r)),
      ),
      child: wrapSafeArea ? SafeArea(child: child) : child,
    );
  }
}
