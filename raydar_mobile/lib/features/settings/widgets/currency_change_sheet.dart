import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

/// Shows a confirmation bottom sheet warning the user that changing their base
/// currency will reset spending limits and alert thresholds.
///
/// Returns `true` if the user confirms, `false` if they cancel or dismiss.
Future<bool> showCurrencyChangeConfirmation({
  required BuildContext context,
  required String oldCurrency,
  required String newCurrency,
}) {
  final colors = context.colorScheme;
  final emphasis = TextStyle(
    fontWeight: FontWeight.w600,
    color: colors.primary,
  );
  return showConfirmationSheet(
    context: context,
    icon: Icons.currency_exchange,
    isDestructive: false,
    accentColor: colors.tertiary,
    title: 'Change currency?',
    messageSpans: [
      const TextSpan(text: 'Changing from '),
      TextSpan(text: oldCurrency, style: emphasis),
      const TextSpan(text: ' to '),
      TextSpan(text: newCurrency, style: emphasis),
      const TextSpan(
        text:
            ' will reset your spending limits and alert thresholds. '
            'You’ll need to set them again in the new currency.',
      ),
    ],
    confirmLabel: 'Change to $newCurrency',
    cancelLabel: 'Keep $oldCurrency',
  );
}
