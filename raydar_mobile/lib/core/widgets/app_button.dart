import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';

enum AppButtonVariant { filled, tonal, outlined, text }

/// Themed button with filled, outlined, and text variants plus a loading state.
class AppButton extends StatelessWidget {
  const AppButton({
    required this.onPressed,
    required this.label,
    this.variant = AppButtonVariant.filled,
    this.isLoading = false,
    this.icon,
    this.iconAlignment = IconAlignment.start,
    super.key,
  });

  final VoidCallback? onPressed;
  final String label;
  final AppButtonVariant variant;
  final bool isLoading;
  final IconData? icon;

  /// Whether [icon] sits before (start) or after (end) the label.
  final IconAlignment iconAlignment;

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
                iconAlignment: iconAlignment,
              )
            : FilledButton(onPressed: effectiveOnPressed, child: child),
      AppButtonVariant.tonal => () {
        final colors = Theme.of(context).colorScheme;
        final style = FilledButton.styleFrom(
          backgroundColor: colors.surfaceContainerHigh,
          foregroundColor: colors.primary,
        );
        return icon != null
            ? FilledButton.icon(
                onPressed: effectiveOnPressed,
                style: style,
                icon: Icon(icon),
                label: child,
                iconAlignment: iconAlignment,
              )
            : FilledButton(
                onPressed: effectiveOnPressed,
                style: style,
                child: child,
              );
      }(),
      AppButtonVariant.outlined =>
        icon != null
            ? OutlinedButton.icon(
                onPressed: effectiveOnPressed,
                icon: Icon(icon),
                label: child,
                iconAlignment: iconAlignment,
              )
            : OutlinedButton(onPressed: effectiveOnPressed, child: child),
      AppButtonVariant.text =>
        icon != null
            ? TextButton.icon(
                onPressed: effectiveOnPressed,
                icon: Icon(icon),
                label: child,
                iconAlignment: iconAlignment,
              )
            : TextButton(onPressed: effectiveOnPressed, child: child),
    };
  }
}
