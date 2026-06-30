import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/features/plus/widgets/confirm_scaffold.dart';

/// Optimistic close when the entitlement webhook lags past the poll cap. Never
/// reads as failure — the purchase succeeded; Plus activates via the app-level
/// listener shortly after.
class ConfirmTimeout extends StatelessWidget {
  const ConfirmTimeout({required this.onDone, super.key});

  final VoidCallback onDone;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return ConfirmScaffold(
      buttonLabel: 'Done',
      onButton: onDone,
      content: [
        const CheckDisc(size: 80),
        AppSpacing.verticalXl,
        Text(
          'Your purchase went through',
          textAlign: TextAlign.center,
          style: context.textTheme.titleLarge?.copyWith(
            color: colors.primary,
            fontWeight: FontWeight.w700,
            letterSpacing: -0.3,
          ),
        ),
        AppSpacing.verticalMd,
        Text(
          'Plus will activate in a moment. You can keep using Raydar — '
          "we'll switch it on automatically.",
          textAlign: TextAlign.center,
          style: context.textTheme.bodyMedium?.copyWith(
            color: colors.onSurfaceVariant,
            height: 1.55,
          ),
        ),
      ],
    );
  }
}
