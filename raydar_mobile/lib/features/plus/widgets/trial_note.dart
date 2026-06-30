import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// Trial-first reassurance under the plan selector. Only shown when the user is
/// still eligible for the intro offer. [label] is the real trial duration read
/// from RevenueCat (e.g. "14-day"), never hardcoded.
class TrialNote extends StatelessWidget {
  const TrialNote({required this.label, super.key});

  final String label;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        Icon(
          Icons.check_circle_outline,
          size: 17.r,
          color: context.colorScheme.tertiary,
        ),
        AppSpacing.horizontalSm,
        Text.rich(
          TextSpan(
            text: '$label free trial · ',
            style: context.textTheme.bodyMedium?.copyWith(
              color: context.colorScheme.primary,
            ),
            children: [
              TextSpan(
                text: 'nothing charged today',
                style: context.textTheme.bodyMedium?.copyWith(
                  color: context.colorScheme.onSurfaceVariant,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}
