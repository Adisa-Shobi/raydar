import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';

class AlreadyCoveredStep extends StatelessWidget {
  const AlreadyCoveredStep({required this.state, super.key});

  final SubmitBankState state;

  @override
  Widget build(BuildContext context) {
    final txType = state.submission!.transactionType;
    final subtitle =
        'We already have a ${txType.capitalized} template for this sender. '
        'You can start tracking transactions immediately — no submission needed.';

    return SubmitStepScaffold(
      body: StatusMessage(
        icon: Icons.check_circle_outline,
        iconColor: context.colorScheme.primary,
        title: 'This sender is already supported',
        subtitle: subtitle,
        actionLabel: 'Got it',
        onAction: () => context.pop(),
        secondaryActionLabel: 'Go to senders',
        onSecondaryAction: () => context.go(Routes.manageSenders),
      ),
    );
  }
}
