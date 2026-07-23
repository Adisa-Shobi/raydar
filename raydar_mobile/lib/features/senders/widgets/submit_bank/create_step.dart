import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/tx_type_chip_row.dart';

/// Create intent — bank name (with known-bank suggestions) + transaction type
/// chip row gated by what the selected bank already has.
class CreateStep extends StatefulWidget {
  const CreateStep({super.key});

  @override
  State<CreateStep> createState() => _CreateStepState();
}

class _CreateStepState extends State<CreateStep> {
  late final TextEditingController _bankNameController;

  @override
  void initState() {
    super.initState();
    _bankNameController = TextEditingController(
      text: context.read<SubmitBankCubit>().state.bankName,
    );
  }

  @override
  void dispose() {
    _bankNameController.dispose();
    super.dispose();
  }

  void _onSuggestionTap(BankSuggestion suggestion) {
    context.read<SubmitBankCubit>().selectSuggestion(suggestion);
    // Draft rows resume the wizard elsewhere; coverage rows canonicalize the
    // visible text (programmatic set doesn't re-fire onChanged).
    if (suggestion.draft == null) {
      _bankNameController.text = suggestion.bankName;
      _bankNameController.selection = TextSelection.collapsed(
        offset: suggestion.bankName.length,
      );
    }
  }

  String _badgeFor(BankSuggestion suggestion) {
    if (suggestion.draft != null) return 'Draft — resume';
    final hasLive =
        suggestion.coverage?.taken.any((t) => t.status == coverageStatusLive) ??
        false;
    return hasLive ? 'In library' : 'In review';
  }

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<SubmitBankCubit>();

    Widget buildSuggestionTile(BankSuggestion suggestion) {
      final colors = context.colorScheme;
      final fallbackIcon = Icon(
        Icons.account_balance_outlined,
        size: 18.r,
        color: colors.onSurfaceVariant,
      );
      return InkWell(
        onTap: () => _onSuggestionTap(suggestion),
        borderRadius: BorderRadius.circular(8),
        child: Container(
          padding: EdgeInsets.symmetric(
            horizontal: AppSpacing.md.w,
            vertical: AppSpacing.md.h,
          ),
          decoration: BoxDecoration(
            color: colors.surfaceContainerHigh,
            borderRadius: BorderRadius.circular(8),
          ),
          child: Row(
            children: [
              SizedBox(
                width: 24.r,
                height: 24.r,
                child: suggestion.logoUrl != null
                    ? ClipRRect(
                        borderRadius: BorderRadius.circular(6),
                        child: AppNetworkImage(
                          imageUrl: suggestion.logoUrl!,
                          errorBuilder: (_, _, _) => fallbackIcon,
                        ),
                      )
                    : fallbackIcon,
              ),
              SizedBox(width: AppSpacing.md.w),
              Expanded(
                child: Text(
                  suggestion.bankName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: context.textTheme.bodyMedium,
                ),
              ),
              Text(
                _badgeFor(suggestion),
                style: context.textTheme.labelSmall?.copyWith(
                  color: colors.onSurfaceVariant,
                ),
              ),
            ],
          ),
        ),
      );
    }

    Widget buildSuggestions() {
      return BlocBuilder<SubmitBankCubit, SubmitBankState>(
        buildWhen: (p, c) => p.suggestions != c.suggestions,
        builder: (context, state) {
          if (state.suggestions.isEmpty) return const SizedBox.shrink();
          return Padding(
            padding: EdgeInsets.only(top: AppSpacing.sm.h),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final (i, suggestion) in state.suggestions.indexed) ...[
                  if (i > 0) SizedBox(height: AppSpacing.sm.h),
                  buildSuggestionTile(suggestion),
                ],
              ],
            ),
          );
        },
      );
    }

    Widget buildCoveredNotice() {
      return BlocBuilder<SubmitBankCubit, SubmitBankState>(
        buildWhen: (p, c) => p.selectedBank != c.selectedBank,
        builder: (context, state) {
          final bank = state.selectedBank;
          if (bank == null || !state.allTypesTaken) {
            return const SizedBox.shrink();
          }
          final allLive = state.takenTypes.values.every(
            (s) => s == coverageStatusLive,
          );
          final message = allLive
              ? 'We already support ${bank.bankName} — no submission needed.'
              : 'All email types for ${bank.bankName} are covered or in review.';
          return Padding(
            padding: EdgeInsets.only(top: AppSpacing.lg.h),
            child: Text(
              message,
              style: context.textTheme.bodySmall?.copyWith(
                color: context.colorScheme.onSurfaceVariant,
              ),
            ),
          );
        },
      );
    }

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
              controller: _bankNameController,
              onChanged: cubit.updateBankName,
            ),
            buildSuggestions(),
            AppSpacing.verticalLg,
            BlocBuilder<SubmitBankCubit, SubmitBankState>(
              buildWhen: (p, c) =>
                  p.transactionType != c.transactionType ||
                  p.isBusy != c.isBusy ||
                  p.selectedBank != c.selectedBank,
              builder: (context, state) => TxTypeChipRow(
                selected: state.transactionType,
                disabled: state.isBusy,
                disabledTypes: state.takenTypes,
                onSelect: cubit.selectTransactionType,
              ),
            ),
            buildCoveredNotice(),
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
