import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/native/native_config.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/date_formatter.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';
import 'package:raydar_mobile/features/transactions/cubit/log_spend_cubit.dart';
import 'package:raydar_mobile/features/transactions/cubit/log_spend_state.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';
import 'package:raydar_mobile/features/transactions/widgets/transaction_amount_section.dart';
import 'package:raydar_mobile/features/transactions/widgets/transaction_type_selector.dart';

/// Hand-logging a transaction: type the amount, tap Add. Every other field
/// opens already holding the answer it usually wants.
class LogSpendScreen extends StatelessWidget {
  const LogSpendScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => LogSpendCubit(
        repository: context.read<TransactionRepository>(),
        settingsRepository: context.read<SettingsRepository>(),
        appEventBus: sl<AppEventBus>(),
        // Published on every dashboard load, so the screen usually doesn't
        // wait on one; the cubit resolves it when it hasn't.
        currency: sl<NativeConfig>().currency,
      )..load(),
      child: const _LogSpendView(),
    );
  }
}

class _LogSpendView extends StatelessWidget {
  const _LogSpendView();

  @override
  Widget build(BuildContext context) {
    return BlocConsumer<LogSpendCubit, LogSpendState>(
      listenWhen: (prev, curr) => prev.status != curr.status,
      listener: (context, state) {
        if (state.status == LogSpendStatus.success) Navigator.of(context).pop();
      },
      builder: (context, state) {
        final cubit = context.read<LogSpendCubit>();
        final isSubmitting = state.status == LogSpendStatus.submitting;
        final isCredit = state.direction.isCredit;

        Widget buildAmount() {
          return AmountInput(
            prefix: state.currencySymbol,
            hintText: '0',
            autofocus: true,
            textStyle: context.textTheme.displayLarge,
            onChanged: cubit.updateAmount,
            onPrefixTap: () => _pickCurrency(context, cubit, state),
          );
        }

        Widget buildMerchant() {
          return AppTextField(
            label: isCredit ? 'Received from' : 'Merchant',
            hint: isCredit ? 'Who sent it?' : 'Where did you spend it?',
            initialValue: state.merchant,
            onChanged: cubit.updateMerchant,
          );
        }

        Widget buildCategory() {
          return SelectorField(
            label: 'Category',
            value: state.category,
            onTap: () => _pickCategory(context, cubit, state),
          );
        }

        Widget buildDate() {
          return SelectorField(
            label: 'Date',
            value: _dateLabel(state.occurredAt),
            onTap: () => _pickDate(context, cubit, state),
          );
        }

        return AppScaffold(
          title: isCredit ? 'Log money in' : 'Log a spend',
          showBackButton: true,
          body: SingleChildScrollView(
            child: Padding(
              padding: EdgeInsets.symmetric(
                horizontal: AppSpacing.xl.w,
                vertical: AppSpacing.lg.h,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (state.errorMessage != null) ...[
                    ErrorBanner(message: state.errorMessage!),
                    AppSpacing.verticalLg,
                  ],
                  SizedBox(height: AppSpacing.xxl.h),
                  buildAmount(),
                  SizedBox(height: AppSpacing.xxl.h),
                  TransactionTypeSelector(
                    value: state.direction,
                    onChanged: cubit.updateDirection,
                  ),
                  AppSpacing.verticalXl,
                  buildMerchant(),
                  AppSpacing.verticalLg,
                  buildCategory(),
                  AppSpacing.verticalLg,
                  CollapsibleSection(title: 'More options', child: buildDate()),
                  SizedBox(height: AppSpacing.xxl.h),
                  AppButton(
                    label: 'Add',
                    isLoading: isSubmitting,
                    onPressed: state.isValid && !isSubmitting
                        ? cubit.submit
                        : null,
                  ),
                  AppSpacing.verticalLg,
                ],
              ),
            ),
          ),
        );
      },
    );
  }

  String _dateLabel(DateTime when) {
    final now = DateTime.now();
    final isToday =
        when.year == now.year && when.month == now.month && when.day == now.day;
    return isToday ? 'Today' : formatShortDate(when);
  }

  Future<void> _pickDate(
    BuildContext context,
    LogSpendCubit cubit,
    LogSpendState state,
  ) async {
    final picked = await showDatePicker(
      context: context,
      initialDate: state.occurredAt,
      // The backend rejects anything older than ten years or in the future.
      firstDate: DateTime.now().subtract(const Duration(days: 365 * 10)),
      lastDate: DateTime.now(),
    );
    if (picked != null) cubit.updateOccurredAt(picked);
  }

  Future<void> _pickCategory(
    BuildContext context,
    LogSpendCubit cubit,
    LogSpendState state,
  ) async {
    final result = await showSelectionSheet<String>(
      context: context,
      title: 'Select Category',
      items: state.categories
          .map((c) => SelectionItem<String>(value: c.name, label: c.name))
          .toList(),
      selectedValue: state.category,
    );

    if (result is Selected<String>) cubit.updateCategory(result.value);
  }

  Future<void> _pickCurrency(
    BuildContext context,
    LogSpendCubit cubit,
    LogSpendState state,
  ) async {
    final result = await showSelectionSheet<String>(
      context: context,
      title: 'Select Currency',
      items: state.currencies
          .map(
            (c) => SelectionItem<String>(value: c.code, label: c.displayLabel),
          )
          .toList(),
      selectedValue: state.currency,
    );

    if (result is Selected<String>) cubit.updateCurrency(result.value);
  }
}
