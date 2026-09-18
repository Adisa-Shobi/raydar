import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/models/transaction.dart';
import 'package:raydar_mobile/core/utils/currency_formatter.dart';

class TransactionAmountSection extends StatelessWidget {
  const TransactionAmountSection({
    required this.transaction,
    required this.isEditing,
    required this.editedAmount,
    required this.onAmountChanged,
    super.key,
  });

  final Transaction transaction;
  final bool isEditing;
  final String? editedAmount;
  final ValueChanged<String> onAmountChanged;

  @override
  Widget build(BuildContext context) {
    final displayAmount =
        editedAmount ??
        transaction.amount.toStringAsFixed(transaction.decimalPlaces);
    final parsedAmount = Decimal.tryParse(displayAmount) ?? transaction.amount;

    final formattedAmount = formatCurrency(
      parsedAmount,
      symbol: transaction.originalCurrency,
      decimalDigits: transaction.decimalPlaces,
    );

    return Container(
      padding: EdgeInsets.symmetric(vertical: AppSpacing.xxxl.h),
      child: Column(
        children: [
          if (isEditing)
            AmountInput(
              initialValue: displayAmount,
              prefix: transaction.originalCurrency,
              onChanged: onAmountChanged,
            )
          else
            Text(
              formattedAmount,
              style: context.textTheme.headlineLarge?.copyWith(
                fontWeight: FontWeight.w700,
                color: context.colorScheme.primary,
                letterSpacing: -0.5,
              ),
              textAlign: TextAlign.center,
            ),
          if (transaction.isMultiCurrency &&
              transaction.convertedAmount != null) ...[
            SizedBox(height: AppSpacing.xs.h),
            Text(
              '~${formatCurrency(transaction.convertedAmount!, symbol: transaction.convertedCurrency ?? '', decimalDigits: transaction.decimalPlaces)}',
              style: context.textTheme.bodyMedium?.copyWith(
                fontWeight: FontWeight.w500,
                color: context.colorScheme.onSurfaceVariant,
              ),
              textAlign: TextAlign.center,
            ),
          ],
          if (transaction.exchangeRate != null &&
              transaction.isMultiCurrency) ...[
            SizedBox(height: AppSpacing.xs.h),
            Text(
              '1 ${transaction.originalCurrency} = ${transaction.exchangeRate!.toStringAsFixed(2)} ${transaction.convertedCurrency ?? ''}',
              style: context.textTheme.labelSmall?.copyWith(
                color: context.colorScheme.onSurfaceVariant.withValues(
                  alpha: 0.6,
                ),
                letterSpacing: 1.5,
              ),
              textAlign: TextAlign.center,
            ),
          ],
        ],
      ),
    );
  }
}

/// Centered single-value currency input — a bold amount with a tinted
/// currency prefix. Shared by the transaction detail editor and the
/// log-spend screen.
class AmountInput extends StatelessWidget {
  const AmountInput({
    required this.prefix,
    required this.onChanged,
    this.initialValue,
    this.hintText,
    this.autofocus = false,
    this.textStyle,
    this.onPrefixTap,
    super.key,
  });

  final String? initialValue;
  final String prefix;
  final ValueChanged<String> onChanged;
  final String? hintText;
  final bool autofocus;

  /// Defaults to `headlineLarge`. Override where the amount is the page's
  /// hero rather than one field among many.
  final TextStyle? textStyle;

  /// When set, the currency prefix becomes the currency picker's trigger.
  final VoidCallback? onPrefixTap;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final base = (textStyle ?? context.textTheme.headlineLarge)?.copyWith(
      fontWeight: FontWeight.w700,
      letterSpacing: -0.5,
    );
    final prefixText = Text(
      prefix,
      style: base?.copyWith(color: AppColors.accentBlue),
    );

    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        if (onPrefixTap == null)
          prefixText
        else
          GestureDetector(
            onTap: onPrefixTap,
            behavior: HitTestBehavior.opaque,
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                prefixText,
                Icon(
                  Icons.expand_more,
                  size: 20.r,
                  color: AppColors.accentBlue,
                ),
              ],
            ),
          ),
        IntrinsicWidth(
          child: TextFormField(
            initialValue: initialValue,
            autofocus: autofocus,
            onChanged: onChanged,
            keyboardType: const TextInputType.numberWithOptions(decimal: true),
            textAlign: TextAlign.center,
            style: base?.copyWith(color: colors.primary),
            decoration: InputDecoration(
              hintText: hintText,
              // Without this the placeholder falls back to the theme's 15sp
              // hint under a display-sized input.
              hintStyle: base?.copyWith(
                color: colors.primary.withValues(alpha: 0.4),
              ),
              border: UnderlineInputBorder(
                borderSide: BorderSide(
                  color: AppColors.accentBlue.withValues(alpha: 0.3),
                ),
              ),
              enabledBorder: UnderlineInputBorder(
                borderSide: BorderSide(
                  color: AppColors.accentBlue.withValues(alpha: 0.3),
                ),
              ),
              focusedBorder: UnderlineInputBorder(
                borderSide: BorderSide(
                  color: AppColors.accentBlue.withValues(alpha: 0.7),
                ),
              ),
              isDense: true,
              contentPadding: EdgeInsets.only(bottom: AppSpacing.xs.h),
            ),
          ),
        ),
      ],
    );
  }
}
