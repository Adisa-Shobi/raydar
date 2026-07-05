import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/feature_gate.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/plus/plus.dart';
import 'package:raydar_mobile/features/senders/cubit/manage_senders_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/manage_senders_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/features/senders/widgets/sender_list_tile.dart';

class ManageSendersScreen extends StatelessWidget {
  const ManageSendersScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) =>
          ManageSendersCubit(repository: context.read<SenderRepository>())
            ..loadSenders(),
      child: const _ManageSendersView(),
    );
  }
}

class _ManageSendersView extends StatelessWidget {
  const _ManageSendersView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Manage Banks',
      showBackButton: true,
      body: BlocConsumer<ManageSendersCubit, ManageSendersState>(
        listenWhen: (prev, curr) =>
            prev.errorMessage != curr.errorMessage && curr.errorMessage != null,
        listener: (context, state) {
          ScaffoldMessenger.of(
            context,
          ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
        },
        builder: (context, state) {
          if (state.status == ManageSendersStatus.loading) {
            return const Center(child: CircularProgressIndicator());
          }

          if (state.status == ManageSendersStatus.failure &&
              state.senders.isEmpty) {
            return StatusMessage(
              icon: Icons.error_outline,
              title: 'Something went wrong',
              subtitle: state.errorMessage ?? 'Could not load senders',
              actionLabel: 'Retry',
              onAction: context.read<ManageSendersCubit>().loadSenders,
            );
          }

          if (state.senders.isEmpty) {
            return StatusMessage(
              icon: Icons.account_balance_outlined,
              title: 'No banks configured',
              subtitle: 'Add banks to start tracking your financial emails.',
              actionLabel: 'Add Bank',
              onAction: () {
                unawaited(_showAddBankOptions(context));
              },
            );
          }

          return ListView(
            padding: EdgeInsets.symmetric(
              horizontal: AppSpacing.xl.w,
              vertical: AppSpacing.lg.h,
            ),
            children: [
              ActionBanner(
                message:
                    "Make sure the email account receiving these receipts is connected.",
                actionLabel: "Email",
                icon: Icons.mail_outline,
                onAction: () => context.push(SettingsRoutes.connectedAccounts),
              ),
              SizedBox(height: AppSpacing.xl.h),

              // Section header
              _SectionHeader(
                count: state.senders.length,
                onAddBank: () {
                  unawaited(_showAddBankOptions(context));
                },
              ),
              SizedBox(height: AppSpacing.lg.h),

              // Sender list
              ...state.senders.map(
                (sender) => Padding(
                  padding: EdgeInsets.only(bottom: AppSpacing.sm.h),
                  child: SenderListTile(
                    sender: sender,
                    onToggleActive: () => context
                        .read<ManageSendersCubit>()
                        .toggleActive(sender.id),
                    onDelete: () => context
                        .read<ManageSendersCubit>()
                        .deleteSender(sender.id),
                  ),
                ),
              ),
            ],
          );
        },
      ),
    );
  }

  Future<void> _showAddBankOptions(BuildContext context) async {
    final colors = context.colorScheme;
    final result = await showModalBottomSheet<String>(
      context: context,
      backgroundColor: Colors.transparent,
      isScrollControlled: true,
      builder: (sheetContext) => Container(
        decoration: BoxDecoration(
          color: colors.surfaceContainerLowest,
          borderRadius: BorderRadius.vertical(top: Radius.circular(24.r)),
        ),
        child: SafeArea(
          child: Padding(
            padding: EdgeInsets.fromLTRB(
              AppSpacing.xl.w,
              0,
              AppSpacing.xl.w,
              AppSpacing.xl.h,
            ),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const DragHandle(),
                AppSpacing.verticalLg,
                Text(
                  'Add a Bank',
                  style: context.textTheme.titleLarge?.copyWith(
                    fontWeight: FontWeight.w700,
                    color: colors.primary,
                  ),
                ),
                AppSpacing.verticalLg,
                FeatureGate(
                  flag: Flag.plusFeatureAi,
                  child: Builder(
                    builder: (context) {
                      final hasPlus = context
                          .watch<EntitlementCubit>()
                          .state
                          .hasPlus;
                      return ActionBanner(
                        message:
                            'Auto parse: Add the email address and name and we will handle the rest.',
                        actionLabel: 'Smart Add',
                        icon: Icons.auto_awesome_outlined,
                        isLocked: !hasPlus,
                        onAction: hasPlus
                            ? () => Navigator.pop(
                                sheetContext,
                                SettingsRoutes.addSender,
                              )
                            : () => showPlusPaywall(sheetContext),
                      );
                    },
                  ),
                ),
                AppSpacing.verticalMd,
                ActionBanner(
                  message:
                      'Supported banks: Use templates to parse the information.',
                  actionLabel: 'Browse',
                  icon: Icons.account_balance_outlined,
                  onAction: () => Navigator.pop(
                    sheetContext,
                    SettingsRoutes.templateLibrary,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );

    if (!context.mounted || result == null) return;

    if (result == SettingsRoutes.templateLibrary) {
      final imported = await context.push<bool>(SettingsRoutes.templateLibrary);
      if (imported == true && context.mounted) {
        unawaited(context.read<ManageSendersCubit>().loadSenders());
      }
    } else {
      await context.push(result);
      if (context.mounted) {
        unawaited(context.read<ManageSendersCubit>().loadSenders());
      }
    }
  }
}

class _SectionHeader extends StatelessWidget {
  const _SectionHeader({required this.count, required this.onAddBank});

  final int count;
  final VoidCallback onAddBank;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Row(
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                'CONFIGURED BANKS',
                style: text.labelSmall?.copyWith(
                  fontWeight: FontWeight.w400,
                  letterSpacing: 1.2,
                  color: colors.onSurfaceVariant,
                ),
              ),
              SizedBox(height: AppSpacing.xs.h),
              Text(
                'Managing $count banks',
                style: text.bodySmall?.copyWith(color: colors.onSurfaceVariant),
              ),
            ],
          ),
        ),
        OutlinedButton.icon(
          onPressed: onAddBank,
          icon: Icon(Icons.add, size: 16.r),
          label: const Text('Add Bank'),
          style: OutlinedButton.styleFrom(
            foregroundColor: AppColors.accentBlue,
            side: BorderSide(
              color: AppColors.accentBlue.withValues(alpha: 0.3),
            ),
            padding: EdgeInsets.symmetric(
              horizontal: AppSpacing.md.w,
              vertical: AppSpacing.sm.h,
            ),
            textStyle: text.labelSmall?.copyWith(fontWeight: FontWeight.w600),
          ),
        ),
      ],
    );
  }
}
