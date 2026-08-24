import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:intl/intl.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_list_cubit.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_list_state.dart';
import 'package:raydar_mobile/features/transactions/widgets/date_picker_field.dart';
import 'package:raydar_mobile/features/transactions/widgets/toggle_chip.dart';
import 'package:skeletonizer/skeletonizer.dart';

/// Shows the transaction filter bottom sheet.
///
/// Returns a [TransactionFilters] when "Apply Filters" is tapped, or `null`
/// if dismissed without applying.
Future<TransactionFilters?> showTransactionFilterSheet({
  required BuildContext context,
  required TransactionFilters currentFilters,
}) {
  return showModalBottomSheet<TransactionFilters>(
    context: context,
    backgroundColor: Colors.transparent,
    isScrollControlled: true,
    builder: (sheetContext) {
      return Padding(
        padding: EdgeInsets.only(
          bottom: MediaQuery.of(sheetContext).viewInsets.bottom,
        ),
        child: AppBottomSheetShell(
          radius: 24,
          maxHeight: 0.85.sh,
          wrapSafeArea: false,
          child: _FilterSheetContent(
            currentFilters: currentFilters,
            cubit: context.read<TransactionListCubit>(),
          ),
        ),
      );
    },
  );
}

class _FilterSheetContent extends StatefulWidget {
  const _FilterSheetContent({
    required this.currentFilters,
    required this.cubit,
  });

  final TransactionFilters currentFilters;
  final TransactionListCubit cubit;

  @override
  State<_FilterSheetContent> createState() => _FilterSheetContentState();
}

class _FilterSheetContentState extends State<_FilterSheetContent> {
  late String? _senderId;
  late String? _senderName;
  late String? _category;
  late DateTime? _dateFrom;
  late DateTime? _dateTo;
  late TextEditingController _minAmountController;
  late TextEditingController _maxAmountController;
  late TextEditingController _dateFromController;
  late TextEditingController _dateToController;

  static final _dateFormat = DateFormat('MMM d, yyyy');

  @override
  void initState() {
    super.initState();
    final f = widget.currentFilters;
    _senderId = f.senderId;
    _senderName = f.senderName;
    _category = f.category;
    _dateFrom = f.dateFrom;
    _dateTo = f.dateTo;
    _minAmountController = TextEditingController(
      text: f.minAmount?.toStringAsFixed(2) ?? '',
    );
    _maxAmountController = TextEditingController(
      text: f.maxAmount?.toStringAsFixed(2) ?? '',
    );
    _dateFromController = TextEditingController(
      text: _dateFrom != null ? _dateFormat.format(_dateFrom!) : '',
    );
    _dateToController = TextEditingController(
      text: _dateTo != null ? _dateFormat.format(_dateTo!) : '',
    );
  }

  @override
  void dispose() {
    _minAmountController.dispose();
    _maxAmountController.dispose();
    _dateFromController.dispose();
    _dateToController.dispose();
    super.dispose();
  }

  void _clearAll() {
    setState(() {
      _senderId = null;
      _senderName = null;
      _category = null;
      _dateFrom = null;
      _dateTo = null;
      _minAmountController.clear();
      _maxAmountController.clear();
      _dateFromController.clear();
      _dateToController.clear();
    });
  }

  void _apply() {
    final minAmount = double.tryParse(_minAmountController.text);
    final maxAmount = double.tryParse(_maxAmountController.text);

    Navigator.of(context).pop(
      TransactionFilters(
        senderId: _senderId,
        senderName: _senderName,
        category: _category,
        dateFrom: _dateFrom,
        dateTo: _dateTo,
        minAmount: minAmount,
        maxAmount: maxAmount,
      ),
    );
  }

  Future<void> _pickDate({required bool isFrom}) async {
    final now = DateTime.now();
    final initial = isFrom ? (_dateFrom ?? now) : (_dateTo ?? now);
    final result = await showDatePicker(
      context: context,
      initialDate: initial,
      firstDate: DateTime(2020),
      lastDate: now,
    );
    if (result != null) {
      setState(() {
        if (isFrom) {
          _dateFrom = result;
          _dateFromController.text = _dateFormat.format(result);
        } else {
          _dateTo = result;
          _dateToController.text = _dateFormat.format(result);
        }
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return BlocProvider.value(
      value: widget.cubit,
      child: GestureDetector(
        onTap: () => FocusScope.of(context).unfocus(),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const DragHandle(),
            buildHeader(context),
            Flexible(
              child: SingleChildScrollView(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  children: [
                    buildDateRangeSection(context),
                    buildSenderSection(context),
                    buildCategorySection(context),
                    buildAmountRangeSection(context),
                  ],
                ),
              ),
            ),
            buildFooter(context),
          ],
        ),
      ),
    );
  }

  Widget buildHeader(BuildContext context) {
    return Padding(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.xl.w,
        vertical: AppSpacing.lg.h,
      ),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.spaceBetween,
        children: [
          Text(
            'Refine Results',
            style: context.textTheme.titleMedium?.copyWith(
              fontWeight: FontWeight.w600,
              color: context.colorScheme.primary,
            ),
          ),
          GestureDetector(
            onTap: _clearAll,
            child: Text(
              'Clear all',
              style: context.textTheme.bodySmall?.copyWith(
                color: AppColors.accentBlue,
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget buildDateRangeSection(BuildContext context) {
    return _FilterSection(
      title: 'Date Range',
      initiallyExpanded: true,
      child: Row(
        children: [
          Expanded(
            child: DatePickerField(
              label: 'FROM',
              hint: 'Start date',
              controller: _dateFromController,
              onTap: () => _pickDate(isFrom: true),
            ),
          ),
          SizedBox(width: AppSpacing.md.w),
          Expanded(
            child: DatePickerField(
              label: 'TO',
              hint: 'End date',
              controller: _dateToController,
              onTap: () => _pickDate(isFrom: false),
            ),
          ),
        ],
      ),
    );
  }

  Widget buildSenderSection(BuildContext context) {
    return _FilterSection(
      title: 'Sender',
      child:
          BlocSelector<
            TransactionListCubit,
            TransactionListState,
            List<Sender>
          >(
            selector: (state) => state.senders,
            builder: (context, senders) {
              final items = senders.isEmpty ? _placeholderSenders : senders;
              return Skeletonizer(
                enabled: senders.isEmpty,
                child: SizedBox(
                  width: double.infinity,
                  child: Wrap(
                    spacing: AppSpacing.sm.w,
                    runSpacing: AppSpacing.sm.h,
                    children: items.map((sender) {
                      return ToggleChip(
                        label: sender.providerName,
                        isSelected: _senderId == sender.id,
                        onTap: () {
                          setState(() {
                            if (_senderId == sender.id) {
                              _senderId = null;
                              _senderName = null;
                            } else {
                              _senderId = sender.id;
                              _senderName = sender.providerName;
                            }
                          });
                        },
                      );
                    }).toList(),
                  ),
                ),
              );
            },
          ),
    );
  }

  Widget buildCategorySection(BuildContext context) {
    return _FilterSection(
      title: 'Category',
      child:
          BlocSelector<
            TransactionListCubit,
            TransactionListState,
            List<TransactionCategory>
          >(
            selector: (state) => state.categories,
            builder: (context, categories) {
              final items = categories.isEmpty
                  ? _placeholderCategories
                  : categories;
              return Skeletonizer(
                enabled: categories.isEmpty,
                child: SizedBox(
                  width: double.infinity,
                  child: Wrap(
                    spacing: AppSpacing.sm.w,
                    runSpacing: AppSpacing.sm.h,
                    children: items.map((cat) {
                      return ToggleChip(
                        label: cat.name,
                        isSelected: _category == cat.name,
                        onTap: () {
                          setState(() {
                            _category = _category == cat.name ? null : cat.name;
                          });
                        },
                      );
                    }).toList(),
                  ),
                ),
              );
            },
          ),
    );
  }

  Widget buildAmountRangeSection(BuildContext context) {
    final symbol = widget.cubit.state.currencySymbol;
    Widget currencyPrefix() => Padding(
      padding: EdgeInsets.only(left: AppSpacing.md.w, right: AppSpacing.xs.w),
      child: Center(
        widthFactor: 1,
        child: Text(symbol, style: context.textTheme.bodyLarge),
      ),
    );
    return _FilterSection(
      title: 'Amount Range',
      child: Row(
        children: [
          Expanded(
            child: AppTextField(
              label: 'MIN AMOUNT',
              hint: '0.00',
              controller: _minAmountController,
              prefixIcon: currencyPrefix(),
              keyboardType: const TextInputType.numberWithOptions(
                decimal: true,
              ),
            ),
          ),
          SizedBox(width: AppSpacing.md.w),
          Expanded(
            child: AppTextField(
              label: 'MAX AMOUNT',
              hint: 'Any',
              controller: _maxAmountController,
              prefixIcon: currencyPrefix(),
              keyboardType: const TextInputType.numberWithOptions(
                decimal: true,
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget buildFooter(BuildContext context) {
    return Container(
      padding: EdgeInsets.fromLTRB(
        AppSpacing.xl.w,
        AppSpacing.lg.h,
        AppSpacing.xl.w,
        AppSpacing.xl.h,
      ),
      decoration: BoxDecoration(
        border: Border(
          top: BorderSide(
            color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
          ),
        ),
      ),
      child: SafeArea(
        top: false,
        child: SizedBox(
          width: double.infinity,
          child: AppButton(label: 'Apply Filters', onPressed: _apply),
        ),
      ),
    );
  }

  static final _placeholderSenders = List.generate(
    4,
    (i) => Sender(
      id: 'skeleton-$i',
      userId: '',
      providerName: 'Loading sender',
      emailProvider: '',
      emailPattern: '',
      isActive: true,
      createdAt: DateTime(2024),
      updatedAt: DateTime(2024),
    ),
  );

  static final _placeholderCategories = List.generate(
    6,
    (i) => TransactionCategory(id: 'skeleton-$i', name: 'Loading'),
  );
}

/// A collapsible filter section with uppercase title and ghost border.
class _FilterSection extends StatelessWidget {
  const _FilterSection({
    required this.title,
    required this.child,
    this.initiallyExpanded = false,
  });

  final String title;
  final Widget child;
  final bool initiallyExpanded;

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: BoxDecoration(
        border: Border(
          bottom: BorderSide(
            color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
          ),
        ),
      ),
      child: Theme(
        data: context.theme.copyWith(dividerColor: Colors.transparent),
        child: ExpansionTile(
          initiallyExpanded: initiallyExpanded,
          tilePadding: EdgeInsets.zero,
          childrenPadding: EdgeInsets.only(bottom: AppSpacing.lg.h),
          title: SectionLabel(title),
          iconColor: context.colorScheme.onSurfaceVariant,
          collapsedIconColor: context.colorScheme.onSurfaceVariant,
          children: [child],
        ),
      ),
    );
  }
}
