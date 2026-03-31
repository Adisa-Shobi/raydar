import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';

enum AppButtonVariant { filled, outlined, text }

/// Themed button with filled, outlined, and text variants plus a loading state.
class AppButton extends StatelessWidget {
  const AppButton({
    required this.onPressed,
    required this.label,
    this.variant = AppButtonVariant.filled,
    this.isLoading = false,
    this.icon,
    super.key,
  });

  final VoidCallback? onPressed;
  final String label;
  final AppButtonVariant variant;
  final bool isLoading;
  final IconData? icon;

  @override
  Widget build(BuildContext context) {
    final effectiveOnPressed = isLoading ? null : onPressed;

    final child = isLoading
        ? SizedBox(
            width: 20.r,
            height: 20.r,
            child: const CircularProgressIndicator(strokeWidth: 2),
          )
        : Text(label);

    return switch (variant) {
      AppButtonVariant.filled =>
        icon != null
            ? FilledButton.icon(
                onPressed: effectiveOnPressed,
                icon: Icon(icon),
                label: child,
              )
            : FilledButton(onPressed: effectiveOnPressed, child: child),
      AppButtonVariant.outlined =>
        icon != null
            ? OutlinedButton.icon(
                onPressed: effectiveOnPressed,
                icon: Icon(icon),
                label: child,
              )
            : OutlinedButton(onPressed: effectiveOnPressed, child: child),
      AppButtonVariant.text =>
        icon != null
            ? TextButton.icon(
                onPressed: effectiveOnPressed,
                icon: Icon(icon),
                label: child,
              )
            : TextButton(onPressed: effectiveOnPressed, child: child),
    };
  }
}
