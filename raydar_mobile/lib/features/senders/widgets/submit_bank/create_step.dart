import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';

/// Create intent — bank name + country.
class CreateStep extends StatelessWidget {
  const CreateStep({super.key});

  Future<void> _pickCountry(BuildContext context, SubmitBankState state) async {
    final cubit = context.read<SubmitBankCubit>();
    final result = await showSelectionSheet<String>(
      context: context,
      title: 'Select country',
      subtitle: 'Where does this bank operate?',
      items: state.countries
          .map((c) => SelectionItem(value: c.code, label: c.name))
          .toList(),
      selectedValue: state.selectedCountry,
      searchable: true,
      searchHint: 'Search countries',
    );
    if (result is Selected<String>) cubit.selectCountry(result.value);
  }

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
              "Tell us which bank this is. We'll generate a one-time code for "
              'your sample.',
            ),
            AppSpacing.verticalXl,
            AppTextField(
              label: 'Bank name',
              hint: 'e.g. Kuda Microfinance Bank',
              // Seed the retained value so a back→forward nav shows what the
              // cubit still holds (the form is intentionally retained).
              initialValue: cubit.state.bankName,
              onChanged: cubit.updateBankName,
            ),
            AppSpacing.verticalLg,
            BlocBuilder<SubmitBankCubit, SubmitBankState>(
              buildWhen: (p, c) =>
                  p.selectedCountry != c.selectedCountry ||
                  p.countries != c.countries,
              builder: (context, state) => SelectorField(
                label: 'Country',
                value: state.selectedCountryName,
                placeholder: 'Select country',
                onTap: () => _pickCountry(context, state),
              ),
            ),
          ],
        ),
      ),
      footer: [
        BlocBuilder<SubmitBankCubit, SubmitBankState>(
          buildWhen: (p, c) => p.isFormValid != c.isFormValid,
          builder: (context, state) => AppButton(
            label: 'Get my code',
            icon: Icons.arrow_forward,
            iconAlignment: IconAlignment.end,
            onPressed: state.isFormValid ? cubit.createIntent : null,
          ),
        ),
      ],
    );
  }
}
