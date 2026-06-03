import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';

/// Animated, screen-reader-announced status line beneath the PIN indicator
/// (e.g. the instruction, "Checking…", or an error).
class PinStatusText extends StatelessWidget {
  const PinStatusText({required this.text, required this.color, super.key});

  final String text;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      liveRegion: true,
      child: AnimatedDefaultTextStyle(
        duration: const Duration(milliseconds: 160),
        style: context.textTheme.bodySmall!.copyWith(color: color),
        child: Text(text),
      ),
    );
  }
}
