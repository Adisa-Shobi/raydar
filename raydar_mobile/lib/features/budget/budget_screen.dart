import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

// Phase 1 shell: nav + route only. Pace overview and data land in a
// later issue (#344/#345 feed this).
class BudgetScreen extends StatelessWidget {
  const BudgetScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return const AppScaffold(
      title: 'Spending',
      body: StatusMessage(
        icon: Icons.account_balance_wallet_outlined,
        title: 'Spending',
        subtitle: 'Your spending pace is coming here soon.',
      ),
    );
  }
}
