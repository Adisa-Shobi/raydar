import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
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
    final colors = context.colorScheme;
    final text = context.textTheme;

    return AppScaffold(
      title: 'Manage Senders',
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
            return _ErrorState(
              message: state.errorMessage ?? 'Could not load senders',
              onRetry: context.read<ManageSendersCubit>().loadSenders,
            );
          }

          if (state.senders.isEmpty) {
            return _EmptyState(onAdd: () => _showAddSheet(context));
          }

          return ListView(
            padding: EdgeInsets.symmetric(
              horizontal: AppSpacing.xl.w,
              vertical: AppSpacing.lg.h,
            ),
            children: [
              // Section header
              Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          'CONFIGURED SENDERS',
                          style: text.labelSmall?.copyWith(
                            fontWeight: FontWeight.w400,
                            letterSpacing: 1.2,
                            color: colors.onSurfaceVariant,
                          ),
                        ),
                        SizedBox(height: AppSpacing.xs.h),
                        Text(
                          'Managing ${state.senders.length} tracking rules',
                          style: text.bodySmall?.copyWith(
                            color: colors.onSurfaceVariant,
                          ),
                        ),
                      ],
                    ),
                  ),
                  OutlinedButton.icon(
                    onPressed: () => _showAddSheet(context),
                    icon: Icon(Icons.add, size: 16.r),
                    label: const Text('Add Sender'),
                    style: OutlinedButton.styleFrom(
                      foregroundColor: AppColors.accentBlue,
                      side: BorderSide(
                        color: AppColors.accentBlue.withValues(alpha: 0.3),
                      ),
                      padding: EdgeInsets.symmetric(
                        horizontal: AppSpacing.md.w,
                        vertical: AppSpacing.sm.h,
                      ),
                      textStyle: text.labelSmall?.copyWith(
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                ],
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

  void _showAddSheet(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    showModalBottomSheet<void>(
      context: context,
      backgroundColor: colors.surfaceContainerLowest,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(16.r)),
      ),
      builder: (sheetContext) {
        return SafeArea(
          child: Padding(
            padding: EdgeInsets.symmetric(
              horizontal: AppSpacing.xl.w,
              vertical: AppSpacing.xl.h,
            ),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                SizedBox(
                  width: double.infinity,
                  child: OutlinedButton.icon(
                    onPressed: () async {
                      Navigator.pop(sheetContext);
                      final added = await context.push<bool>(Routes.addSender);
                      if (added == true && context.mounted) {
                        context.read<ManageSendersCubit>().loadSenders();
                      }
                    },
                    icon: const Icon(Icons.edit_outlined),
                    label: const Text('Add Manually'),
                    style: OutlinedButton.styleFrom(
                      padding: EdgeInsets.symmetric(vertical: AppSpacing.lg.h),
                      side: BorderSide(
                        color: colors.outlineVariant.withValues(alpha: 0.3),
                      ),
                    ),
                  ),
                ),
                AppSpacing.verticalLg,
                Row(
                  children: [
                    Expanded(
                      child: Divider(
                        color: colors.primary.withValues(alpha: 0.1),
                      ),
                    ),
                    Padding(
                      padding: const EdgeInsets.symmetric(
                        horizontal: AppSpacing.lg,
                      ),
                      child: Text(
                        'OR',
                        style: text.bodySmall?.copyWith(
                          color: colors.primary.withValues(alpha: 0.3),
                          letterSpacing: 1.2,
                          fontWeight: FontWeight.w500,
                        ),
                      ),
                    ),
                    Expanded(
                      child: Divider(
                        color: colors.primary.withValues(alpha: 0.1),
                      ),
                    ),
                  ],
                ),
                AppSpacing.verticalLg,
                SizedBox(
                  width: double.infinity,
                  child: OutlinedButton.icon(
                    onPressed: () async {
                      Navigator.pop(sheetContext);
                      final imported = await context.push<bool>(
                        Routes.templateLibrary,
                      );
                      if (imported == true && context.mounted) {
                        context.read<ManageSendersCubit>().loadSenders();
                      }
                    },
                    icon: const Icon(Icons.download_outlined),
                    label: const Text('Import from Templates'),
                    style: OutlinedButton.styleFrom(
                      padding: EdgeInsets.symmetric(vertical: AppSpacing.lg.h),
                      side: BorderSide(
                        color: colors.outlineVariant.withValues(alpha: 0.3),
                      ),
                    ),
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _EmptyState extends StatelessWidget {
  const _EmptyState({required this.onAdd});

  final VoidCallback onAdd;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Center(
      child: Padding(
        padding: EdgeInsets.symmetric(horizontal: AppSpacing.xxl.w),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              Icons.mail_outline,
              size: 48.r,
              color: colors.onSurfaceVariant.withValues(alpha: 0.4),
            ),
            SizedBox(height: AppSpacing.lg.h),
            Text(
              'No senders configured',
              style: text.titleMedium?.copyWith(
                fontWeight: FontWeight.w600,
                color: colors.onSurface,
              ),
            ),
            SizedBox(height: AppSpacing.sm.h),
            Text(
              'Add senders to start tracking your financial emails.',
              style: text.bodySmall?.copyWith(color: colors.onSurfaceVariant),
              textAlign: TextAlign.center,
            ),
            SizedBox(height: AppSpacing.xl.h),
            AppButton(label: 'Add Sender', onPressed: onAdd),
          ],
        ),
      ),
    );
  }
}

class _ErrorState extends StatelessWidget {
  const _ErrorState({required this.message, required this.onRetry});

  final String message;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Center(
      child: Padding(
        padding: EdgeInsets.symmetric(horizontal: AppSpacing.xxl.w),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              Icons.error_outline,
              size: 48.r,
              color: colors.onSurfaceVariant.withValues(alpha: 0.4),
            ),
            SizedBox(height: AppSpacing.lg.h),
            Text(
              'Something went wrong',
              style: text.titleMedium?.copyWith(color: colors.onSurface),
            ),
            SizedBox(height: AppSpacing.sm.h),
            Text(
              message,
              style: text.bodySmall?.copyWith(color: colors.onSurfaceVariant),
              textAlign: TextAlign.center,
            ),
            SizedBox(height: AppSpacing.xl.h),
            AppButton(label: 'Retry', onPressed: onRetry),
          ],
        ),
      ),
    );
  }
}
