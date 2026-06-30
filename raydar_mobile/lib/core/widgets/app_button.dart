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
    this.foregroundColor,
    super.key,
  });

  final VoidCallback? onPressed;
  final String label;
  final AppButtonVariant variant;
  final bool isLoading;
  final IconData? icon;

  /// Whether [icon] sits before (start) or after (end) the label.
  final IconAlignment iconAlignment;

  /// Overrides the foreground (text/icon) colour for any variant.
  final Color? foregroundColor;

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
      AppButtonVariant.filled => () {
        final style = foregroundColor != null
            ? FilledButton.styleFrom(foregroundColor: foregroundColor)
            : null;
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
      AppButtonVariant.tonal => () {
        final colors = Theme.of(context).colorScheme;
        final style = FilledButton.styleFrom(
          backgroundColor: colors.surfaceContainerHigh,
          foregroundColor: foregroundColor ?? colors.primary,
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
      AppButtonVariant.outlined => () {
        final style = foregroundColor != null
            ? OutlinedButton.styleFrom(foregroundColor: foregroundColor)
            : null;
        return icon != null
            ? OutlinedButton.icon(
                onPressed: effectiveOnPressed,
                style: style,
                icon: Icon(icon),
                label: child,
                iconAlignment: iconAlignment,
              )
            : OutlinedButton(
                onPressed: effectiveOnPressed,
                style: style,
                child: child,
              );
      }(),
      AppButtonVariant.text => () {
        final style = foregroundColor != null
            ? TextButton.styleFrom(foregroundColor: foregroundColor)
            : null;
        return icon != null
            ? TextButton.icon(
                onPressed: effectiveOnPressed,
                style: style,
                icon: Icon(icon),
                label: child,
                iconAlignment: iconAlignment,
              )
            : TextButton(
                onPressed: effectiveOnPressed,
                style: style,
                child: child,
              );
      }(),
    };
  }
}
