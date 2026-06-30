import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:intl/intl.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/transactions/widgets/detail_field_row.dart';
import 'package:raydar_mobile/features/transactions/widgets/toggle_chip.dart';

class TransactionDetailFields extends StatelessWidget {
  const TransactionDetailFields({
    required this.transaction,
    required this.isEditing,
    required this.editedMerchant,
    required this.editedCategory,
    required this.categories,
    required this.onMerchantChanged,
    required this.onCategoryChanged,
    super.key,
  });

  final Transaction transaction;
  final bool isEditing;
  final String? editedMerchant;
  final String? editedCategory;
  final List<TransactionCategory> categories;
  final ValueChanged<String> onMerchantChanged;
  final ValueChanged<String> onCategoryChanged;

  @override
  Widget build(BuildContext context) {
    final merchantName =
        transaction.merchantName ?? Transaction.unknownMerchant;
    final rawName = transaction.rawMerchantName;
    final showRawName = rawName != null && rawName != merchantName;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        DetailFieldRow(
          label: 'Merchant',
          value: editedMerchant ?? merchantName,
          secondaryValue: showRawName ? rawName : null,
          secondaryStyle: context.textTheme.labelSmall?.copyWith(
            color: context.colorScheme.onSurfaceVariant.withValues(alpha: 0.5),
            fontFamily: 'monospace',
          ),
          child: isEditing
              ? _InlineTextField(
                  initialValue: editedMerchant ?? merchantName,
                  onChanged: onMerchantChanged,
                )
              : null,
        ),
        SizedBox(height: AppSpacing.xl.h),
        DetailFieldRow(
          label: 'Description',
          value: transaction.description ?? '---',
        ),
        SizedBox(height: AppSpacing.xl.h),
        DetailFieldRow(
          label: 'Date',
          value: DateFormat(
            'MMMM d, y • HH:mm',
          ).format(transaction.transactionDate.toLocal()),
        ),
        SizedBox(height: AppSpacing.xl.h),
        _buildCategoryField(context),
        SizedBox(height: AppSpacing.xl.h),
        _buildPaymentTypeRow(context),
      ],
    );
  }

  Widget _buildCategoryField(BuildContext context) {
    final category = editedCategory ?? transaction.category;
    final subcategory = transaction.subcategory;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const SectionLabel('Category'),
        SizedBox(height: AppSpacing.sm.h),
        Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            ToggleChip(
              label: category,
              isSelected: isEditing,
              selectedColor: AppColors.accentBlue,
              onTap: isEditing
                  ? () => _showCategoryPicker(context, category)
                  : () {},
            ),
            if (subcategory != null) ...[
              SizedBox(width: AppSpacing.sm.w),
              ToggleChip(label: subcategory, isSelected: false, onTap: () {}),
            ],
          ],
        ),
      ],
    );
  }

  Widget _buildPaymentTypeRow(BuildContext context) {
    final colors = context.colorScheme;

    return Padding(
      padding: EdgeInsets.only(top: AppSpacing.lg.h),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const SectionLabel('Payment Method'),
                SizedBox(height: AppSpacing.xs.h),
                Row(
                  children: [
                    Icon(
                      paymentMethodIcon(transaction.paymentMethod),
                      size: 18.r,
                      color: colors.onSurfaceVariant,
                    ),
                    SizedBox(width: AppSpacing.sm.w),
                    Text(
                      snakeCaseToTitleCase(transaction.paymentMethod),
                      style: context.textTheme.bodyMedium?.copyWith(
                        fontWeight: FontWeight.w500,
                        color: colors.primary,
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
          Expanded(
            child: DetailFieldRow(
              label: 'Type',
              value: snakeCaseToTitleCase(transaction.transactionType),
            ),
          ),
        ],
      ),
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
}

class _InlineTextField extends StatelessWidget {
  const _InlineTextField({required this.initialValue, required this.onChanged});

  final String initialValue;
  final ValueChanged<String> onChanged;

  @override
  Widget build(BuildContext context) {
    return TextFormField(
      initialValue: initialValue,
      onChanged: onChanged,
      style: context.textTheme.bodyMedium?.copyWith(
        fontWeight: FontWeight.w500,
        color: context.colorScheme.primary,
      ),
      decoration: InputDecoration(
        isDense: true,
        contentPadding: EdgeInsets.symmetric(
          horizontal: AppSpacing.md.w,
          vertical: AppSpacing.sm.h,
        ),
        filled: true,
        fillColor: AppColors.accentBlue.withValues(alpha: 0.04),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: BorderSide(
            color: AppColors.accentBlue.withValues(alpha: 0.3),
          ),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: BorderSide(
            color: AppColors.accentBlue.withValues(alpha: 0.3),
          ),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: BorderSide(
            color: AppColors.accentBlue.withValues(alpha: 0.3),
          ),
        ),
      ),
    );
  }
}
