import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:intl/intl.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/currency_formatter.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

class ReviewCard extends StatelessWidget {
  const ReviewCard({
    required this.transaction,
    required this.isEditing,
    required this.categories,
    required this.onToggleEdit,
    required this.onMerchantChanged,
    required this.onCategoryChanged,
    required this.onAmountChanged,
    this.editedMerchant,
    this.editedCategory,
    this.editedAmount,
    super.key,
  });

  final Transaction transaction;
  final bool isEditing;
  final List<TransactionCategory> categories;
  final VoidCallback onToggleEdit;
  final ValueChanged<String> onMerchantChanged;
  final ValueChanged<String> onCategoryChanged;
  final ValueChanged<String> onAmountChanged;
  final String? editedMerchant;
  final String? editedCategory;
  final double? editedAmount;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Container(
      width: double.infinity,
      padding: EdgeInsets.all(AppSpacing.xl.r),
      decoration: BoxDecoration(
        color: colors.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(16.r),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          _buildHeader(context, colors, text),
          SizedBox(height: AppSpacing.xl.h),
          _buildDetailRows(context, colors, text),
          SizedBox(height: AppSpacing.xl.h),
          _buildConfidenceRow(colors, text),
          SizedBox(height: AppSpacing.xxl.h),
          Center(
            child: AppButton(
              label: isEditing ? 'Cancel' : 'Edit',
              variant: AppButtonVariant.outlined,
              onPressed: onToggleEdit,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildHeader(
    BuildContext context,
    ColorScheme colors,
    TextTheme text,
  ) {
    final displayName = transaction.merchantName ?? Transaction.unknownMerchant;

    if (isEditing) {
      return AppTextField(
        label: 'Merchant',
        hint: displayName,
        onChanged: onMerchantChanged,
      );
    }

    return Text(
      displayName,
      style: text.titleMedium?.copyWith(color: colors.primary),
    );
  }

  Widget _buildDetailRows(
    BuildContext context,
    ColorScheme colors,
    TextTheme text,
  ) {
    final displayAmount = transaction.convertedAmount ?? transaction.amount;
    final formattedAmount = formatCurrency(
      displayAmount,
      symbol: transaction.displaySymbol,
      decimalDigits: transaction.decimalPlaces,
    );
    final formattedDate = DateFormat.yMMMd().format(
      transaction.transactionDate,
    );
    final displayCategory = editedCategory ?? transaction.category;

    return Column(
      children: [
        if (isEditing) ...[
          AppTextField(
            label: 'Amount',
            hint: formattedAmount,
            keyboardType: const TextInputType.numberWithOptions(decimal: true),
            onChanged: onAmountChanged,
          ),
          SizedBox(height: AppSpacing.lg.h),
          _buildCategoryEditor(context, colors, text, displayCategory),
        ] else ...[
          _buildRow('Amount', formattedAmount, colors, text),
          SizedBox(height: AppSpacing.lg.h),
          _buildRow('Date', formattedDate, colors, text),
          SizedBox(height: AppSpacing.lg.h),
          _buildRow('Category', displayCategory, colors, text),
        ],
      ],
    );
  }

  Widget _buildCategoryEditor(
    BuildContext context,
    ColorScheme colors,
    TextTheme text,
    String currentCategory,
  ) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'Category',
          style: text.bodySmall?.copyWith(color: colors.onSurfaceVariant),
        ),
        SizedBox(height: AppSpacing.sm.h),
        GestureDetector(
          onTap: () => _showCategoryPicker(context, currentCategory),
          child: Container(
            width: double.infinity,
            padding: EdgeInsets.symmetric(
              horizontal: AppSpacing.lg.w,
              vertical: AppSpacing.md.h,
            ),
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(8.r),
              border: Border.all(
                color: colors.outlineVariant.withValues(alpha: 0.15),
              ),
            ),
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    currentCategory,
                    style: text.bodyLarge?.copyWith(color: colors.onSurface),
                  ),
                ),
                Icon(
                  Icons.chevron_right,
                  size: 20.r,
                  color: colors.onSurfaceVariant,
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

  Widget _buildConfidenceRow(ColorScheme colors, TextTheme text) {
    final percentage = (transaction.confidenceScore * 100).toInt();
    final confidenceColor = TransactionTile.confidenceColor(
      transaction.confidenceScore,
    );

    String confidenceLabel;
    if (transaction.confidenceScore >= 0.8) {
      confidenceLabel = 'High';
    } else if (transaction.confidenceScore >= 0.5) {
      confidenceLabel = 'Medium';
    } else {
      confidenceLabel = 'Low';
    }

    return Row(
      children: [
        Text(
          'Confidence',
          style: text.bodySmall?.copyWith(color: colors.onSurfaceVariant),
        ),
        const Spacer(),
        Container(
          width: 8.r,
          height: 8.r,
          decoration: BoxDecoration(
            color: confidenceColor,
            shape: BoxShape.circle,
          ),
        ),
        SizedBox(width: AppSpacing.sm.w),
        Text(
          '$percentage% ($confidenceLabel)',
          style: text.bodyMedium?.copyWith(color: colors.onSurface),
        ),
      ],
    );
  }

  Widget _buildRow(
    String label,
    String value,
    ColorScheme colors,
    TextTheme text,
  ) {
    return Row(
      children: [
        Text(
          label,
          style: text.bodySmall?.copyWith(color: colors.onSurfaceVariant),
        ),
        const Spacer(),
        Text(value, style: text.bodyMedium?.copyWith(color: colors.onSurface)),
      ],
    );
  }
}
