import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';

const _txTypes = [
  (value: 'debit', label: 'Debit'),
  (value: 'credit', label: 'Credit'),
  (value: 'reversal', label: 'Reversal'),
];

/// Create intent — bank name + transaction type chip row.
class CreateStep extends StatelessWidget {
  const CreateStep({super.key});

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<SubmitBankCubit>();

    return SubmitStepScaffold(
      title: 'Add a bank',
      onBack: cubit.backToOptIn,
      body: Padding(
        padding: submitPad(context),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            submitIntro(
              context,
              "Tell us which bank and email type you're submitting. "
              "We'll generate a one-time code for your sample.",
            ),
            AppSpacing.verticalXl,
            AppTextField(
              label: 'Bank name',
              hint: 'e.g. Kuda Microfinance Bank',
              initialValue: cubit.state.bankName,
              onChanged: cubit.updateBankName,
            ),
            AppSpacing.verticalLg,
            BlocBuilder<SubmitBankCubit, SubmitBankState>(
              buildWhen: (p, c) =>
                  p.transactionType != c.transactionType ||
                  p.isBusy != c.isBusy,
              builder: (context, state) => _TxTypeChipRow(
                selected: state.transactionType,
                disabled: state.isBusy,
                onSelect: cubit.selectTransactionType,
              ),
            ),
          ],
        ),
      ),
      footer: [
        BlocBuilder<SubmitBankCubit, SubmitBankState>(
          buildWhen: (p, c) =>
              p.isFormValid != c.isFormValid || p.isBusy != c.isBusy,
          builder: (context, state) => AppButton(
            label: 'Get my code',
            icon: Icons.arrow_forward,
            iconAlignment: IconAlignment.end,
            onPressed: (state.isFormValid && !state.isBusy)
                ? cubit.createIntent
                : null,
          ),
        ),
      ],
    );
  }
}

class _TxTypeChipRow extends StatelessWidget {
  const _TxTypeChipRow({
    required this.selected,
    required this.disabled,
    required this.onSelect,
  });

  final String? selected;
  final bool disabled;
  final ValueChanged<String> onSelect;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'Transaction type',
          style: context.textTheme.bodySmall?.copyWith(
            color: colors.onSurfaceVariant,
          ),
        ),
        SizedBox(height: AppSpacing.sm.h),
        Opacity(
          opacity: disabled ? 0.4 : 1.0,
          child: Row(
            children: _txTypes.map((tx) {
              final isSelected = selected == tx.value;
              return Padding(
                padding: EdgeInsets.only(right: AppSpacing.sm.w),
                child: Semantics(
                  button: true,
                  selected: isSelected,
                  label: tx.label,
                  child: InkWell(
                    onTap: disabled ? null : () => onSelect(tx.value),
                    borderRadius: BorderRadius.circular(8),
                    child: Container(
                      padding: EdgeInsets.symmetric(
                        vertical: AppSpacing.md.h,
                        horizontal: AppSpacing.lg.w,
                      ),
                      constraints: BoxConstraints(minHeight: 44.h),
                      decoration: BoxDecoration(
                        color: isSelected
                            ? colors.primary
                            : colors.surfaceContainerHigh,
                        borderRadius: BorderRadius.circular(8),
                      ),
                      alignment: Alignment.center,
                      child: Text(
                        tx.label,
                        style: context.textTheme.labelMedium?.copyWith(
                          color: isSelected
                              ? colors.onPrimary
                              : colors.onSurfaceVariant,
                          fontWeight: FontWeight.w500,
                        ),
                      ),
                    ),
                  ),
                ),
              );
            }).toList(),
          ),
        ),
      ],
    );
  }
}
