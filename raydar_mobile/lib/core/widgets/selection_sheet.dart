import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// An item in a [showSelectionSheet].
class SelectionItem<T> {
  const SelectionItem({required this.value, required this.label});

  final T value;
  final String label;
}

/// Result from [showSelectionSheet].
///
/// `null` means the sheet was dismissed without action.
sealed class SelectionResult<T> {}

class Selected<T> extends SelectionResult<T> {
  Selected(this.value);
  final T value;
}

class Cleared<T> extends SelectionResult<T> {}

/// Shows a modal bottom sheet with a list of selectable items.
///
/// When [clearLabel] is provided, a reset option is shown at the top.
/// Returns [Selected] with the chosen value, [Cleared] if reset was tapped,
/// or `null` if the sheet was dismissed.
Future<SelectionResult<T>?> showSelectionSheet<T>({
  required BuildContext context,
  required String title,
  required List<SelectionItem<T>> items,
  T? selectedValue,
  String? subtitle,
  String? clearLabel,
  String confirmLabel = 'Apply Selection',
  bool searchable = false,
  String searchHint = 'Search',
}) {
  final colors = context.colorScheme;

  return showModalBottomSheet<SelectionResult<T>>(
    context: context,
    backgroundColor: Colors.transparent,
    isScrollControlled: true,
    builder: (sheetContext) {
      return Padding(
        // Keep the search field above the keyboard.
        padding: EdgeInsets.only(
          bottom: MediaQuery.of(sheetContext).viewInsets.bottom,
        ),
        child: Container(
          constraints: BoxConstraints(maxHeight: 0.85.sh),
          decoration: BoxDecoration(
            color: colors.surfaceContainerLowest,
            borderRadius: BorderRadius.vertical(top: Radius.circular(24.r)),
          ),
          child: _SelectionSheetBody<T>(
            title: title,
            subtitle: subtitle,
            items: items,
            initialValue: selectedValue,
            clearLabel: clearLabel,
            confirmLabel: confirmLabel,
            searchable: searchable,
            searchHint: searchHint,
          ),
        ),
      );
    },
  );
}

class _SelectionSheetBody<T> extends StatefulWidget {
  const _SelectionSheetBody({
    required this.title,
    this.subtitle,
    required this.items,
    required this.initialValue,
    this.clearLabel,
    required this.confirmLabel,
    this.searchable = false,
    this.searchHint = 'Search',
  });

  final String title;
  final String? subtitle;
  final List<SelectionItem<T>> items;
  final T? initialValue;
  final String? clearLabel;
  final String confirmLabel;
  final bool searchable;
  final String searchHint;

  @override
  State<_SelectionSheetBody<T>> createState() => _SelectionSheetBodyState<T>();
}

class _SelectionSheetBodyState<T> extends State<_SelectionSheetBody<T>> {
  late T? _selected;
  String _query = '';

  @override
  void initState() {
    super.initState();
    _selected = widget.initialValue;
  }

  List<SelectionItem<T>> get _visibleItems {
    if (_query.trim().isEmpty) return widget.items;
    final q = _query.trim().toLowerCase();
    return widget.items
        .where((i) => i.label.toLowerCase().contains(q))
        .toList();
  }

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        // Drag handle
        Padding(
          padding: EdgeInsets.only(
            top: AppSpacing.lg.h,
            bottom: AppSpacing.sm.h,
          ),
          child: Container(
            width: 40.w,
            height: AppSpacing.xs.h,
            decoration: BoxDecoration(
              color: colors.outlineVariant.withValues(alpha: 0.4),
              borderRadius: BorderRadius.circular(2.r),
            ),
          ),
        ),

        // Header
        Container(
          width: double.infinity,
          padding: EdgeInsets.fromLTRB(
            AppSpacing.xl.w,
            AppSpacing.sm.h,
            AppSpacing.xl.w,
            AppSpacing.lg.h,
          ),
          decoration: BoxDecoration(
            border: Border(
              bottom: BorderSide(
                color: colors.outlineVariant.withValues(alpha: 0.15),
              ),
            ),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                widget.title,
                style: text.titleLarge?.copyWith(
                  fontWeight: FontWeight.w700,
                  color: colors.primary,
                ),
              ),
              if (widget.subtitle != null) ...[
                SizedBox(height: AppSpacing.xs.h),
                Text(
                  widget.subtitle!,
                  style: text.bodySmall?.copyWith(
                    color: colors.onSurfaceVariant,
                  ),
                ),
              ],
            ],
          ),
        ),

        // Search field
        if (widget.searchable)
          Padding(
            padding: EdgeInsets.fromLTRB(
              AppSpacing.xl.w,
              AppSpacing.lg.h,
              AppSpacing.xl.w,
              0,
            ),
            child: TextField(
              autofocus: false,
              onChanged: (v) => setState(() => _query = v),
              decoration: InputDecoration(
                hintText: widget.searchHint,
                prefixIcon: const Icon(Icons.search),
              ),
            ),
          ),

        // Scrollable list
        Flexible(
          child: ListView(
            shrinkWrap: true,
            padding: EdgeInsets.symmetric(
              horizontal: AppSpacing.xl.w,
              vertical: AppSpacing.lg.h,
            ),
            children: [
              if (widget.clearLabel != null && _query.trim().isEmpty)
                _buildItem(
                  label: widget.clearLabel!,
                  isSelected: _selected == null,
                  onTap: () => setState(() => _selected = null),
                  colors: colors,
                  text: text,
                ),
              ..._visibleItems.map(
                (item) => _buildItem(
                  label: item.label,
                  isSelected: item.value == _selected,
                  onTap: () => setState(() => _selected = item.value),
                  colors: colors,
                  text: text,
                ),
              ),
            ],
          ),
        ),

        // Footer
        Container(
          width: double.infinity,
          padding: EdgeInsets.fromLTRB(
            AppSpacing.xl.w,
            AppSpacing.lg.h,
            AppSpacing.xl.w,
            AppSpacing.lg.h,
          ),
          decoration: BoxDecoration(
            border: Border(
              top: BorderSide(
                color: colors.outlineVariant.withValues(alpha: 0.15),
              ),
            ),
          ),
          child: SafeArea(
            child: SizedBox(
              width: double.infinity,
              child: FilledButton(
                onPressed: () {
                  if (_selected == null && widget.clearLabel != null) {
                    Navigator.pop(context, Cleared<T>());
                  } else if (_selected != null) {
                    Navigator.pop(context, Selected<T>(_selected as T));
                  } else {
                    Navigator.pop(context);
                  }
                },
                child: Text(widget.confirmLabel),
              ),
            ),
          ),
        ),
      ],
    );
  }

  Widget _buildItem({
    required String label,
    required bool isSelected,
    required VoidCallback onTap,
    required ColorScheme colors,
    required TextTheme text,
  }) {
    return Padding(
      padding: EdgeInsets.only(bottom: AppSpacing.sm.h),
      child: GestureDetector(
        onTap: onTap,
        child: AnimatedContainer(
          duration: const Duration(milliseconds: 200),
          padding: EdgeInsets.all(AppSpacing.lg.r),
          decoration: BoxDecoration(
            color: isSelected
                ? colors.primaryContainer.withValues(alpha: 0.3)
                : Colors.transparent,
            borderRadius: BorderRadius.circular(12.r),
            border: Border.all(
              color: isSelected
                  ? colors.primary.withValues(alpha: 0.1)
                  : Colors.transparent,
            ),
          ),
          child: Row(
            children: [
              Expanded(
                child: Text(
                  label,
                  style: text.bodyLarge?.copyWith(
                    color: isSelected ? colors.primary : colors.onSurface,
                    fontWeight: isSelected ? FontWeight.w600 : FontWeight.w400,
                  ),
                ),
              ),
              if (isSelected)
                Icon(Icons.check_circle, color: colors.primary, size: 22.r),
            ],
          ),
        ),
      ),
    );
  }
}
