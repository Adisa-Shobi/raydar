import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/currency_formatter.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_detail_cubit.dart';
import 'package:raydar_mobile/features/transactions/cubit/transaction_detail_state.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';
import 'package:raydar_mobile/features/transactions/widgets/detail_field_row.dart';
import 'package:raydar_mobile/features/transactions/widgets/review_summary_card.dart';
import 'package:raydar_mobile/features/transactions/widgets/toggle_chip.dart';

class TransactionDetailScreen extends StatelessWidget {
  const TransactionDetailScreen({required this.transactionId, super.key});

  final String transactionId;

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => TransactionDetailCubit(
        repository: context.read<TransactionRepository>(),
      )..loadTransaction(transactionId),
      child: const _TransactionDetailView(),
    );
  }
}

class _TransactionDetailView extends StatelessWidget {
  const _TransactionDetailView();

  @override
  Widget build(BuildContext context) {
    return BlocConsumer<TransactionDetailCubit, TransactionDetailState>(
      listenWhen: (prev, curr) {
        if (prev.status != curr.status &&
            curr.status == TransactionDetailStatus.saved) {
          return true;
        }
        if (prev.errorMessage != curr.errorMessage &&
            curr.errorMessage != null) {
          return true;
        }
        return false;
      },
      listener: (context, state) {
        if (state.status == TransactionDetailStatus.saved) {
          ScaffoldMessenger.of(
            context,
          ).showSnackBar(const SnackBar(content: Text('Transaction updated')));
        } else if (state.errorMessage != null) {
          ScaffoldMessenger.of(
            context,
          ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
        }
      },
      builder: (context, state) {
        final cubit = context.read<TransactionDetailCubit>();

        PreferredSizeWidget buildAppBar() {
          return AppBar(
            automaticallyImplyLeading: false,
            leading: GestureDetector(
              onTap: () => context.pop(),
              behavior: HitTestBehavior.opaque,
              child: Center(
                child: Icon(
                  Icons.arrow_back,
                  size: 24.r,
                  color: context.colorScheme.primary,
                ),
              ),
            ),
            leadingWidth: 56.w,
            titleTextStyle: context.textTheme.titleMedium,
            title: Text(
              state.transaction?.merchantName ?? 'Transaction',
              overflow: TextOverflow.ellipsis,
            ),
            centerTitle: true,
            elevation: 0,
            scrolledUnderElevation: 0,
            backgroundColor: context.colorScheme.surface,
            surfaceTintColor: Colors.transparent,
            bottom: PreferredSize(
              preferredSize: const Size.fromHeight(1),
              child: Container(
                height: 1,
                color: context.colorScheme.outlineVariant.withValues(
                  alpha: 0.15,
                ),
              ),
            ),
            actions: [
              if (state.transaction != null && !state.isEditing)
                GestureDetector(
                  onTap: cubit.startEditing,
                  child: Padding(
                    padding: EdgeInsets.only(right: AppSpacing.lg.w),
                    child: Center(
                      child: Text(
                        'Edit',
                        style: context.textTheme.bodyMedium?.copyWith(
                          fontWeight: FontWeight.w500,
                          color: AppColors.accentBlue,
                        ),
                      ),
                    ),
                  ),
                ),
            ],
          );
        }

        if (state.status == TransactionDetailStatus.loading ||
            state.status == TransactionDetailStatus.initial) {
          return AppScaffold(
            appBar: buildAppBar(),
            body: const Center(child: CircularProgressIndicator()),
          );
        }

        if (state.status == TransactionDetailStatus.failure &&
            state.transaction == null) {
          return AppScaffold(
            appBar: buildAppBar(),
            body: StatusMessage(
              icon: Icons.cloud_off_outlined,
              title: 'Something went wrong',
              subtitle:
                  state.errorMessage ?? 'Could not load transaction details',
              actionLabel: 'Try again',
              onAction: cubit.retry,
              actionVariant: AppButtonVariant.outlined,
            ),
          );
        }

        final transaction = state.transaction!;
        final isSaving = state.status == TransactionDetailStatus.saving;

        Widget buildAmountSection() {
          final displayAmount = state.editedAmount ?? transaction.amount;
          final formattedAmount = formatCurrency(
            displayAmount,
            symbol: transaction.originalCurrency,
            decimalDigits: transaction.decimalPlaces,
          );

          return Container(
            padding: EdgeInsets.symmetric(vertical: AppSpacing.xxxl.h),
            child: Column(
              children: [
                if (state.isEditing)
                  _AmountInput(
                    initialValue: displayAmount.toStringAsFixed(
                      transaction.decimalPlaces,
                    ),
                    prefix: transaction.originalCurrency,
                    onChanged: cubit.updateAmount,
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

        Widget buildDetailFields() {
          final merchantName =
              transaction.merchantName ?? Transaction.unknownMerchant;
          final rawName = transaction.rawMerchantName;
          final showRawName = rawName != null && rawName != merchantName;

          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // Merchant
              DetailFieldRow(
                label: 'Merchant',
                value: state.editedMerchant ?? merchantName,
                secondaryValue: showRawName ? rawName : null,
                secondaryStyle: context.textTheme.labelSmall?.copyWith(
                  color: context.colorScheme.onSurfaceVariant.withValues(
                    alpha: 0.5,
                  ),
                  fontFamily: 'monospace',
                ),
                child: state.isEditing
                    ? _InlineTextField(
                        initialValue: state.editedMerchant ?? merchantName,
                        onChanged: cubit.updateMerchant,
                      )
                    : null,
              ),
              SizedBox(height: AppSpacing.xl.h),
              // Description
              DetailFieldRow(
                label: 'Description',
                value: transaction.description ?? '---',
              ),
              SizedBox(height: AppSpacing.xl.h),
              // Date
              DetailFieldRow(
                label: 'Date',
                value: DateFormat(
                  'MMMM d, y • HH:mm',
                ).format(transaction.transactionDate.toLocal()),
              ),
              SizedBox(height: AppSpacing.xl.h),
              // Category (chips)
              _buildCategoryField(context, state, transaction, cubit),
              SizedBox(height: AppSpacing.xl.h),
              // Payment Method + Type — 2-column grid
              _buildPaymentTypeRow(context, transaction),
            ],
          );
        }

        Widget buildReviewSummary() {
          return ReviewSummaryCard(
            confidenceScore: transaction.confidenceScore,
            reviewStatus: transaction.reviewStatus,
          );
        }

        return AppScaffold(
          appBar: buildAppBar(),
          bottomNavigationBar: state.isEditing
              ? SafeArea(
                  child: Container(
                    padding: EdgeInsets.symmetric(
                      horizontal: AppSpacing.xl.w,
                      vertical: AppSpacing.lg.h,
                    ),
                    decoration: BoxDecoration(
                      color: context.colorScheme.surface,
                      border: Border(
                        top: BorderSide(
                          color: context.colorScheme.outlineVariant.withValues(
                            alpha: 0.15,
                          ),
                        ),
                      ),
                    ),
                    child: Row(
                      children: [
                        Expanded(
                          child: AppButton(
                            onPressed: cubit.cancelEditing,
                            label: 'Cancel',
                            variant: AppButtonVariant.outlined,
                          ),
                        ),
                        SizedBox(width: AppSpacing.md.w),
                        Expanded(
                          child: AppButton(
                            onPressed: state.hasEdits
                                ? cubit.saveChanges
                                : null,
                            label: 'Save Changes',
                            variant: AppButtonVariant.filled,
                            isLoading: isSaving,
                          ),
                        ),
                      ],
                    ),
                  ),
                )
              : null,
          body: SingleChildScrollView(
            child: SafeArea(
              bottom: false,
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    buildAmountSection(),
                    SizedBox(height: AppSpacing.xxl.h),
                    buildDetailFields(),
                    SizedBox(height: AppSpacing.xxxl.h),
                    buildReviewSummary(),
                    SizedBox(height: AppSpacing.xxl.h),
                  ],
                ),
              ),
            ),
          ),
        );
      },
    );
  }

  Widget _buildCategoryField(
    BuildContext context,
    TransactionDetailState state,
    Transaction transaction,
    TransactionDetailCubit cubit,
  ) {
    final category = state.editedCategory ?? transaction.category;
    final subcategory = transaction.subcategory;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SectionLabel('Category'),
        SizedBox(height: AppSpacing.sm.h),
        Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            ToggleChip(
              label: category,
              isSelected: state.isEditing,
              selectedColor: AppColors.accentBlue,
              onTap: state.isEditing
                  ? () => _showCategoryPicker(
                      context,
                      category,
                      state.categories,
                      cubit.updateCategory,
                    )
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

  Widget _buildPaymentTypeRow(BuildContext context, Transaction transaction) {
    final colors = context.colorScheme;

    return Padding(
      padding: EdgeInsets.only(top: AppSpacing.lg.h),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // Payment Method
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SectionLabel('Payment Method'),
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
          // Type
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
}

// ── Private widgets ────────────────────────────────────────────────────────

class _AmountInput extends StatelessWidget {
  const _AmountInput({
    required this.initialValue,
    required this.prefix,
    required this.onChanged,
  });

  final String initialValue;
  final String prefix;
  final ValueChanged<String> onChanged;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        Text(
          prefix,
          style: context.textTheme.headlineLarge?.copyWith(
            fontWeight: FontWeight.w700,
            color: AppColors.accentBlue,
            letterSpacing: -0.5,
          ),
        ),
        IntrinsicWidth(
          child: TextFormField(
            initialValue: initialValue,
            onChanged: onChanged,
            keyboardType: const TextInputType.numberWithOptions(decimal: true),
            textAlign: TextAlign.center,
            style: context.textTheme.headlineLarge?.copyWith(
              fontWeight: FontWeight.w700,
              color: colors.primary,
              letterSpacing: -0.5,
            ),
            decoration: InputDecoration(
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

// ── Helpers ────────────────────────────────────────────────────────────────

Future<void> _showCategoryPicker(
  BuildContext context,
  String currentCategory,
  List<TransactionCategory> categories,
  ValueChanged<String> onChanged,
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
    onChanged(result.value);
  }
}
