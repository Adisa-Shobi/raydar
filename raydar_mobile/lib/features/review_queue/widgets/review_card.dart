import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:google_fonts/google_fonts.dart';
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
  final double? editedAmount;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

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
                _buildMerchantSection(colors, text),
                SizedBox(height: AppSpacing.xxl.h),
                _buildAmountSection(colors),
                SizedBox(height: AppSpacing.xxl.h),
                _buildConfidencePill(colors),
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

  Widget _buildMerchantSection(ColorScheme colors, TextTheme text) {
    final displayName = transaction.merchantName ?? Transaction.unknownMerchant;

    return Column(
      children: [
        _buildLabel('Merchant', colors),
        SizedBox(height: AppSpacing.xs.h),
        Text(
          displayName,
          style: text.headlineSmall?.copyWith(
            fontWeight: FontWeight.w500,
            color: colors.primary,
            letterSpacing: -0.5,
          ),
          textAlign: TextAlign.center,
        ),
      ],
    );
  }

  Widget _buildAmountSection(ColorScheme colors) {
    final displayAmount = editedAmount ?? transaction.amount;
    final formattedAmount = formatCurrency(
      displayAmount,
      symbol: transaction.originalCurrency,
      decimalDigits: transaction.decimalPlaces,
    );

    return Column(
      children: [
        _buildLabel('Amount', colors),
        SizedBox(height: AppSpacing.sm.h),
        if (isEditing)
          _buildCenteredInput(
            initialValue: displayAmount.toStringAsFixed(
              transaction.decimalPlaces,
            ),
            onChanged: onAmountChanged,
            colors: colors,
            keyboardType: const TextInputType.numberWithOptions(decimal: true),
            prefix: transaction.originalCurrency,
            style: GoogleFonts.inter(
              fontSize: 48.sp,
              fontWeight: FontWeight.w500,
              color: colors.primary,
              letterSpacing: -2,
            ),
          )
        else
          Text(
            formattedAmount,
            style: GoogleFonts.inter(
              fontSize: 56.sp,
              fontWeight: FontWeight.w500,
              color: colors.primary,
              letterSpacing: -2,
            ),
            textAlign: TextAlign.center,
          ),
      ],
    );
  }

  Widget _buildConfidencePill(ColorScheme colors) {
    final percentage = (transaction.confidenceScore * 100).toInt();
    final confidenceColor = TransactionTile.confidenceColor(
      transaction.confidenceScore,
    );

    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.lg.w,
        vertical: AppSpacing.sm.h,
      ),
      decoration: BoxDecoration(
        color: colors.surfaceContainerLow,
        borderRadius: BorderRadius.circular(20.r),
        border: Border.all(color: colors.outlineVariant.withValues(alpha: 0.1)),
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
            style: GoogleFonts.inter(
              fontSize: 10.sp,
              fontWeight: FontWeight.w600,
              color: colors.onSurfaceVariant,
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
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _buildLabel(label, colors, align: TextAlign.start),
        SizedBox(height: AppSpacing.sm.h),
        GestureDetector(
          onTap: onTap,
          child: Container(
            width: double.infinity,
            padding: EdgeInsets.all(AppSpacing.lg.r),
            decoration: BoxDecoration(
              color: colors.surfaceContainerLow.withValues(alpha: 0.5),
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
                  color: colors.onSurfaceVariant.withValues(alpha: 0.6),
                ),
                SizedBox(width: AppSpacing.lg.w),
                Expanded(
                  child: Text(
                    value,
                    style: text.bodyLarge?.copyWith(color: colors.onSurface),
                  ),
                ),
                if (showChevron)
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

  // --- Shared helpers ---

  Widget _buildLabel(
    String label,
    ColorScheme colors, {
    TextAlign align = TextAlign.center,
  }) {
    final child = Text(
      label.toUpperCase(),
      style: GoogleFonts.inter(
        fontSize: 10.sp,
        fontWeight: FontWeight.w300,
        color: colors.onSurfaceVariant.withValues(alpha: 0.7),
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

  Widget _buildCenteredInput({
    required String initialValue,
    required ValueChanged<String> onChanged,
    required ColorScheme colors,
    required TextStyle style,
    TextInputType? keyboardType,
    String? prefix,
  }) {
    final underlineColor = colors.outlineVariant.withValues(alpha: 0.3);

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
