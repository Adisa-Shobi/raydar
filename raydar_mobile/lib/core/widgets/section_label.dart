import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';

/// Uppercase section header used across screens.
/// Renders in `labelSmall`, `onSurfaceVariant`, bold, with wide letter spacing.
class SectionLabel extends StatelessWidget {
  const SectionLabel(this.text, {super.key});

  final String text;

  @override
  Widget build(BuildContext context) {
    return Text(
      text.toUpperCase(),
      style: context.textTheme.labelSmall?.copyWith(
        color: context.colorScheme.onSurfaceVariant,
        fontWeight: FontWeight.w700,
        letterSpacing: 1.5,
      ),
    );
  }
}
