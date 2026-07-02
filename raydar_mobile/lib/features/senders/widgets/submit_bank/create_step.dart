import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/tx_type_chip_row.dart';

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
              builder: (context, state) => TxTypeChipRow(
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
