import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_info_row.dart';

/// Email-not-connected gate.
class GateStep extends StatelessWidget {
  const GateStep({super.key});

  @override
  Widget build(BuildContext context) {
    return SubmitStepScaffold(
      onBack: () => context.pop(),
      body: Padding(
        padding: submitPad(context),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            submitIconTile(context, Icons.mark_email_unread_outlined),
            AppSpacing.verticalXl,
            submitHeading(context, 'Connect your email first'),
            AppSpacing.verticalMd,
            submitIntro(
              context,
              'To add a bank, we pick up the sample email you forward. That '
              'needs a connected mailbox — it’s how we match your code and '
              'redact personal info automatically.',
            ),
            AppSpacing.verticalXxl,
            const SubmitInfoRow(
              icon: Icons.verified_user_outlined,
              tone: SubmitInfoTone.positive,
              title: 'Read-only and private',
              body: 'We only look for the one email carrying your code.',
            ),
            AppSpacing.verticalXl,
            const SubmitInfoRow(
              icon: Icons.content_cut_outlined,
              tone: SubmitInfoTone.accent,
              title: 'Personal info removed automatically',
              body:
                  'Account numbers, names and balances are stripped before '
                  'review.',
            ),
          ],
        ),
      ),
      footer: [
        AppButton(
          label: 'Connect email',
          onPressed: () => context.push(SettingsRoutes.connectedAccounts),
        ),
        AppButton(
          label: 'Not now',
          variant: AppButtonVariant.text,
          onPressed: () => context.pop(),
        ),
      ],
    );
  }
}
