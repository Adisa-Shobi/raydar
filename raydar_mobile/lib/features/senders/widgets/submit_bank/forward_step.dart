import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/submit_bank_state.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/code_hero_card.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/email_chip.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/forward_step_item.dart';
import 'package:raydar_mobile/features/senders/widgets/submit_bank/submit_step_scaffold.dart';
import 'package:url_launcher/url_launcher.dart';

/// Forward instructions — navy code hero + countdown + stepper. The code/email
/// copy state lives in two [CopyableBuilder]s; the countdown lives in
/// [CodeHeroCard], so this widget itself is stateless.
class ForwardStep extends StatelessWidget {
  const ForwardStep({required this.state, super.key});

  final SubmitBankState state;

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<SubmitBankCubit>();
    final submission = state.submission!;
    final email = state.forwardEmail ?? 'your connected email';

    return CopyableBuilder(
      text: submission.token,
      builder: (context, codeCopied, codeCopiedOnce, copyCode) {
        return CopyableBuilder(
          text: email,
          builder: (context, emailCopied, emailCopiedOnce, copyEmail) {
            return SubmitStepScaffold(
              title: 'Forward your sample',
              onBack: () => _confirmLeave(context),
              body: Padding(
                padding: submitPad(context),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    CodeHeroCard(
                      code: submission.token,
                      tokenExpiresAt: submission.tokenExpiresAt,
                      copied: codeCopied,
                      onCopy: copyCode,
                    ),
                    AppSpacing.verticalXl,
                    ForwardStepItem(
                      n: 1,
                      done: codeCopiedOnce,
                      title: 'Copy your code',
                      body:
                          "You'll paste it into the email subject in a moment.",
                    ),
                    ForwardStepItem(
                      n: 2,
                      title: 'Find a recent email from ${submission.bankName}',
                      body:
                          'Any transaction alert or statement in your mail app works.',
                    ),
                    ForwardStepItem(
                      n: 3,
                      done: emailCopiedOnce,
                      title: 'Forward it to your connected email',
                      trailing: EmailChip(
                        email: email,
                        copied: emailCopied,
                        onCopy: copyEmail,
                      ),
                    ),
                    ForwardStepItem(
                      n: 4,
                      last: true,
                      title: 'Paste the code into the subject line, then send',
                    ),
                    AppSpacing.verticalSm,
                    _forwardingNote(context),
                  ],
                ),
              ),
              footer: [
                AppButton(
                  label: "I've forwarded the email",
                  onPressed: cubit.startWaiting,
                ),
                AppButton(
                  label: 'Open email app',
                  variant: AppButtonVariant.tonal,
                  icon: Icons.open_in_new,
                  onPressed: () => _openEmailApp(context),
                ),
              ],
            );
          },
        );
      },
    );
  }

  Widget _forwardingNote(BuildContext context) {
    final colors = context.colorScheme;
    return Container(
      padding: EdgeInsets.all(AppSpacing.md.w),
      decoration: BoxDecoration(
        color: colors.surfaceContainerLow,
        borderRadius: BorderRadius.circular(10),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(
            Icons.forward_to_inbox_outlined,
            size: 18.r,
            color: colors.onSurfaceVariant,
          ),
          AppSpacing.horizontalSm,
          Expanded(
            child: Text(
              'Forwarding sends the email to your connected inbox, '
              'which is the one we watch for your code.',
              style: context.textTheme.bodySmall?.copyWith(
                color: colors.onSurfaceVariant,
                height: 1.45,
              ),
            ),
          ),
        ],
      ),
    );
  }

  Future<void> _confirmLeave(BuildContext context) async {
    final leave = await showConfirmationSheet(
      context: context,
      icon: Icons.bookmark_outline,
      title: 'Leave the submission?',
      message:
          'Your submission is saved. Resume it anytime from Requested Banks.',
      confirmLabel: 'Leave',
      cancelLabel: 'Stay',
    );
    if (!leave || !context.mounted) return;
    context.pop();
  }

  /// Launch directly and handle failure rather than gating on `canLaunchUrl`,
  /// which returns false on Android 11+ without `<queries>` manifest entries
  /// even when the launch would succeed.
  Future<void> _openEmailApp(BuildContext context) async {
    try {
      await launchUrl(
        Uri(scheme: 'mailto'),
        mode: LaunchMode.externalApplication,
      );
    } catch (_) {
      if (context.mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text("Couldn't open your email app.")),
        );
      }
    }
  }
}
