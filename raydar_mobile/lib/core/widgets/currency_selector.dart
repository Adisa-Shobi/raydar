import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/selection_sheet.dart';

/// A tappable card that displays the currently selected currency and opens a
/// [showSelectionSheet] to pick a different one.
///
/// Used by the onboarding preferences screen and the currency & display
/// settings screen.
class CurrencySelector extends StatelessWidget {
  const CurrencySelector({
    required this.currencies,
    required this.selectedCode,
    required this.onSelected,
    super.key,
  });

  final List<Currency> currencies;
  final String selectedCode;
  final ValueChanged<String> onSelected;

  String get _displayLabel {
    final match = currencies.where((c) => c.code == selectedCode).firstOrNull;
    if (match != null) return '${match.code} (${match.name})';
    return selectedCode;
  }

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return GestureDetector(
      onTap: currencies.isEmpty
          ? null
          : () async {
              final result = await showSelectionSheet<String>(
                context: context,
                title: 'Select Currency',
                subtitle: 'Choose your primary currency',
                items: currencies
                    .map(
                      (c) => SelectionItem(
                        value: c.code,
                        label: '${c.code} (${c.name})',
                      ),
                    )
                    .toList(),
                selectedValue: selectedCode,
              );
              if (!context.mounted) return;
              if (result case Selected(:final value)) {
                onSelected(value);
              }
            },
      child: Container(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.lg.w,
          vertical: AppSpacing.md.h,
        ),
        decoration: BoxDecoration(
          color: colors.surfaceContainerLowest,
          borderRadius: BorderRadius.circular(12.r),
          border: Border.all(
            color: colors.outlineVariant.withValues(alpha: 0.15),
          ),
        ),
        child: Row(
          children: [
            Container(
              width: 36.r,
              height: 36.r,
              decoration: BoxDecoration(
                color: colors.primary.withValues(alpha: 0.1),
                borderRadius: BorderRadius.circular(8.r),
              ),
              alignment: Alignment.center,
              child: Text(
                _symbolForSelected,
                style: context.textTheme.titleMedium?.copyWith(
                  color: colors.primary,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ),
            SizedBox(width: AppSpacing.md.w),
            Expanded(
              child: Text(
                _displayLabel,
                style: context.textTheme.bodyLarge?.copyWith(
                  color: colors.onSurface,
                ),
              ),
            ),
            Icon(Icons.unfold_more, color: colors.onSurfaceVariant, size: 20.r),
          ],
        ),
      ),
    );
  }

  String get _symbolForSelected {
    final match = currencies.where((c) => c.code == selectedCode).firstOrNull;
    return match?.symbol ?? '\$';
  }
}
