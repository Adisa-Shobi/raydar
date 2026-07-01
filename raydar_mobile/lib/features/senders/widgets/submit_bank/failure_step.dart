import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';

/// Full-screen failure with a retry that re-runs the connection gate.
class FailureStep extends StatelessWidget {
  const FailureStep({required this.state, super.key});

  final SubmitBankState state;

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<SubmitBankCubit>();
    return AppScaffold(
      appBar: submitAppBar(context, onBack: () => context.pop()),
      body: StatusMessage(
        icon: Icons.cloud_off_outlined,
        title: 'Something went wrong',
        subtitle: state.errorMessage ?? 'Please try again.',
        actionLabel: 'Try again',
        onAction: cubit.checkConnection,
        actionVariant: AppButtonVariant.outlined,
        secondaryActionLabel: 'Close',
        onSecondaryAction: () => context.pop(),
      ),
    );
  }
}
