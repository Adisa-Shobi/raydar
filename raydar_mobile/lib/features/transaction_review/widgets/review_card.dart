import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:intl/intl.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/currency_formatter.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

class ReviewCard extends StatelessWidget {
  const ReviewCard({
    required this.transaction,
    required this.isEditing,
    required this.categories,
    required this.onCategoryChanged,
    required this.onAmountChanged,
    this.editedCategory,
    this.editedAmount,
    super.key,
  });

  final Transaction transaction;
  final bool isEditing;
  final List<TransactionCategory> categories;
  final ValueChanged<String> onCategoryChanged;
  final ValueChanged<String> onAmountChanged;
  final String? editedCategory;
  final Decimal? editedAmount;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Container(
      width: double.infinity,
      decoration: BoxDecoration(
        color: colors.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(16.r),
        border: Border.all(
          color: colors.outlineVariant.withValues(alpha: 0.15),
        ),
      ),
      child: Column(
        children: [
          // Hero section — merchant, amount, confidence
          Padding(
            padding: EdgeInsets.fromLTRB(
              AppSpacing.xxl.w,
              AppSpacing.xxl.h,
              AppSpacing.xxl.w,
              AppSpacing.xl.h,
            ),
            child: Column(
              children: [
                _buildMerchantSection(context),
                SizedBox(height: AppSpacing.xxl.h),
                _buildAmountSection(context),
                SizedBox(height: AppSpacing.xxl.h),
                _buildConfidencePill(context),
              ],
            ),
          ),
          // Divider
          Container(
            height: 1,
            color: colors.outlineVariant.withValues(alpha: 0.15),
          ),
          // Detail fields
          Expanded(
            child: SingleChildScrollView(
              padding: EdgeInsets.symmetric(
                horizontal: AppSpacing.xl.w,
                vertical: AppSpacing.xxl.h,
              ),
              child: Column(
                children: [
                  _buildFieldRow(
                    context,
                    label: 'Transaction Date',
                    icon: Icons.calendar_today,
                    value: DateFormat(
                      'MMMM d, y',
                    ).format(transaction.transactionDate),
                  ),
                  SizedBox(height: AppSpacing.xl.h),
                  _buildFieldRow(
                    context,
                    label: 'Category',
                    icon: Icons.category_outlined,
                    value: editedCategory ?? transaction.category,
                    onTap: isEditing
                        ? () => _showCategoryPicker(
                            context,
                            editedCategory ?? transaction.category,
                          )
                        : null,
                    showChevron: isEditing,
                    highlighted: isEditing,
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildMerchantSection(BuildContext context) {
    final displayName = transaction.merchantName ?? Transaction.unknownMerchant;

    return Column(
      children: [
        _buildLabel(context, 'Merchant'),
        SizedBox(height: AppSpacing.xs.h),
        Text(
          displayName,
          style: context.textTheme.headlineSmall?.copyWith(
            fontWeight: FontWeight.w500,
            color: context.colorScheme.primary,
            letterSpacing: -0.5,
          ),
          textAlign: TextAlign.center,
        ),
      ],
    );
  }

  Widget _buildAmountSection(BuildContext context) {
    final displayAmount = editedAmount ?? transaction.amount;
    final formattedAmount = formatCurrency(
      displayAmount,
      currencyCode: transaction.originalCurrency,
      decimalDigits: transaction.decimalPlaces,
    );
    final amountStyle = context.textTheme.displayMedium?.copyWith(
      fontWeight: FontWeight.w500,
      color: context.colorScheme.primary,
      letterSpacing: -2,
    );

    return Column(
      children: [
        _buildLabel(context, 'Amount'),
        SizedBox(height: AppSpacing.sm.h),
        if (isEditing)
          _buildCenteredInput(
            context,
            initialValue: displayAmount.toStringAsFixed(
              transaction.decimalPlaces,
            ),
            onChanged: onAmountChanged,
            keyboardType: const TextInputType.numberWithOptions(decimal: true),
            prefix: currencySymbolFor(transaction.originalCurrency),
            style: amountStyle,
          )
        else
          FittedBox(
            fit: BoxFit.scaleDown,
            child: Text(formattedAmount, style: amountStyle, maxLines: 1),
          ),
      ],
    );
  }

  Widget _buildConfidencePill(BuildContext context) {
    final percentage = (transaction.confidenceScore * 100).toInt();
    final score = transaction.confidenceScore;
    final confidenceColor = score >= 0.8
        ? AppColors.confidenceHigh
        : score >= 0.5
        ? AppColors.confidenceMedium
        : AppColors.confidenceLow;

    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.lg.w,
        vertical: AppSpacing.sm.h,
      ),
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(20.r),
        border: Border.all(
          color: context.colorScheme.outlineVariant.withValues(alpha: 0.1),
        ),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(
            width: 6.r,
            height: 6.r,
            decoration: BoxDecoration(
              color: confidenceColor,
              shape: BoxShape.circle,
            ),
          ),
          SizedBox(width: AppSpacing.sm.w),
          Text(
            '$percentage% Confidence',
            style: context.textTheme.labelSmall?.copyWith(
              fontWeight: FontWeight.w600,
              color: context.colorScheme.onSurfaceVariant,
              letterSpacing: 1.5,
            ),
          ),
        ],
      ),
    );
  }

  /// Unified field row: label + container with icon, value, optional tap/chevron.
  Widget _buildFieldRow(
    BuildContext context, {
    required String label,
    required IconData icon,
    required String value,
    VoidCallback? onTap,
    bool showChevron = false,
    bool highlighted = false,
  }) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _buildLabel(context, label, align: TextAlign.start),
        SizedBox(height: AppSpacing.sm.h),
        GestureDetector(
          onTap: onTap,
          child: Container(
            width: double.infinity,
            padding: EdgeInsets.all(AppSpacing.lg.r),
            decoration: BoxDecoration(
              color: context.colorScheme.surfaceContainerLow.withValues(
                alpha: 0.5,
              ),
              borderRadius: BorderRadius.circular(12.r),
              border: highlighted
                  ? Border.all(
                      color: AppColors.accentBlue.withValues(alpha: 0.3),
                    )
                  : null,
            ),
            child: Row(
              children: [
                Icon(
                  icon,
                  size: 20.r,
                  color: context.colorScheme.onSurfaceVariant.withValues(
                    alpha: 0.6,
                  ),
                ),
                SizedBox(width: AppSpacing.lg.w),
                Expanded(
                  child: Text(
                    value,
                    style: context.textTheme.bodyLarge?.copyWith(
                      color: context.colorScheme.onSurface,
                    ),
                  ),
                ),
                if (showChevron)
                  Icon(
                    Icons.chevron_right,
                    size: 20.r,
                    color: context.colorScheme.onSurfaceVariant,
                  ),
              ],
            ),
          ),
        ),
      ],
    );
  }

  Future<void> _showCategoryPicker(
    BuildContext context,
    String currentCategory,
  ) async {
    final items = categories
        .map((c) => SelectionItem<String>(value: c.name, label: c.name))
        .toList();

    final result = await showSelectionSheet<String>(
      context: context,
      title: 'Select Category',
      items: items,
      selectedValue: currentCategory,
    );

    if (result is Selected<String>) {
      onCategoryChanged(result.value);
    }
  }

  // --- Shared helpers ---

  Widget _buildLabel(
    BuildContext context,
    String label, {
    TextAlign align = TextAlign.center,
  }) {
    final child = Text(
      label.toUpperCase(),
      style: context.textTheme.labelSmall?.copyWith(
        fontWeight: FontWeight.w300,
        color: context.colorScheme.onSurfaceVariant.withValues(alpha: 0.7),
        letterSpacing: 2,
      ),
      textAlign: align,
    );

    if (align == TextAlign.start) {
      return Padding(
        padding: EdgeInsets.only(left: AppSpacing.xs.w),
        child: child,
      );
    }
    return child;
  }

  Widget _buildCenteredInput(
    BuildContext context, {
    required String initialValue,
    required ValueChanged<String> onChanged,
    required TextStyle? style,
    TextInputType? keyboardType,
    String? prefix,
  }) {
    final underlineColor = context.colorScheme.outlineVariant.withValues(
      alpha: 0.3,
    );

    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        if (prefix != null) Text(prefix, style: style),
        IntrinsicWidth(
          child: TextFormField(
            initialValue: initialValue,
            onChanged: onChanged,
            keyboardType: keyboardType,
            textAlign: TextAlign.center,
            style: style,
            decoration: InputDecoration(
              border: UnderlineInputBorder(
                borderSide: BorderSide(color: underlineColor),
              ),
              enabledBorder: UnderlineInputBorder(
                borderSide: BorderSide(color: underlineColor),
              ),
              focusedBorder: UnderlineInputBorder(
                borderSide: BorderSide(
                  color: AppColors.accentBlue.withValues(alpha: 0.5),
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
