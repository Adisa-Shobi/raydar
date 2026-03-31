import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';

class StepIndicator extends StatelessWidget {
  const StepIndicator({required this.current, required this.total, super.key});

  final int current;
  final int total;

  @override
  Widget build(BuildContext context) {
    return Text(
      '$current / $total',
      style: context.textTheme.bodySmall?.copyWith(
        color: context.colorScheme.onSurfaceVariant,
        fontWeight: FontWeight.w500,
      ),
    );
  }
}
