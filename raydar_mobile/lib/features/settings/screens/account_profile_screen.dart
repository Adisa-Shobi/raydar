import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/initials.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';

class AccountProfileScreen extends StatelessWidget {
  const AccountProfileScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Account',
      showBackButton: true,
      body: BlocBuilder<AuthCubit, AuthState>(
        builder: (context, state) {
          final email = state.userEmail ?? '';
          final name = state.userName ?? 'User';
          final provider = state.user?.provider ?? '';

          Widget buildAvatar() {
            final colors = context.colorScheme;

            return Column(
              children: [
                Container(
                  width: 96.r,
                  height: 96.r,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: colors.primary.withValues(alpha: 0.05),
                    border: Border.all(
                      color: colors.outlineVariant.withValues(alpha: 0.15),
                    ),
                  ),
                  child: Center(
                    child: Text(
                      extractInitials(name),
                      style: context.textTheme.headlineMedium?.copyWith(
                        color: colors.primary,
                      ),
                    ),
                  ),
                ),
                AppSpacing.verticalLg,
                Text(
                  name,
                  style: context.textTheme.titleMedium?.copyWith(
                    color: colors.primary,
                  ),
                ),
              ],
            );
          }

          Widget buildDetails() {
            final colors = context.colorScheme;

            return Container(
              padding: EdgeInsets.all(AppSpacing.xl.w),
              decoration: BoxDecoration(
                color: colors.surfaceContainerLowest,
                borderRadius: BorderRadius.circular(12),
                border: Border.all(
                  color: colors.outlineVariant.withValues(alpha: 0.15),
                ),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  _DetailField(
                    label: 'Email Address',
                    value: email,
                    trailing: Icon(
                      Icons.lock_outline,
                      size: 18.r,
                      color: colors.onSurfaceVariant.withValues(alpha: 0.4),
                    ),
                  ),
                  AppSpacing.verticalXl,
                  _DetailField(
                    label: 'Auth Provider',
                    child: Container(
                      padding: EdgeInsets.symmetric(
                        horizontal: AppSpacing.md.w,
                        vertical: AppSpacing.xs.h,
                      ),
                      decoration: BoxDecoration(
                        color: colors.surfaceContainerLow,
                        borderRadius: BorderRadius.circular(AppSpacing.xxl),
                      ),
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Icon(
                            _providerIcon(provider),
                            size: 14.r,
                            color: colors.onSurface,
                          ),
                          AppSpacing.horizontalSm,
                          Text(
                            _formatProvider(provider),
                            style: context.textTheme.labelMedium?.copyWith(
                              color: colors.onSurface,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ],
              ),
            );
          }

          return Column(
            children: [
              Expanded(
                child: SingleChildScrollView(
                  child: Padding(
                    padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        AppSpacing.verticalXxl,
                        buildAvatar(),
                        AppSpacing.verticalXxxl,
                        const SectionLabel('Personal Details'),
                        AppSpacing.verticalSm,
                        buildDetails(),
                      ],
                    ),
                  ),
                ),
              ),
              Padding(
                padding: EdgeInsets.fromLTRB(
                  AppSpacing.xl.w,
                  AppSpacing.md.h,
                  AppSpacing.xl.w,
                  AppSpacing.xl.h,
                ),
                child: SizedBox(
                  width: double.infinity,
                  child: FilledButton(
                    onPressed: () => context.push(SettingsRoutes.deleteAccount),
                    style: FilledButton.styleFrom(
                      backgroundColor: context.colorScheme.error.withValues(
                        alpha: 0.1,
                      ),
                      foregroundColor: context.colorScheme.error,
                    ),
                    child: const Text('Delete account'),
                  ),
                ),
              ),
            ],
          );
        },
      ),
    );
  }
}

String _formatProvider(String provider) {
  if (provider.isEmpty) return 'Email';
  return provider[0].toUpperCase() + provider.substring(1);
}

IconData _providerIcon(String provider) {
  return switch (provider.toLowerCase()) {
    'google' => Icons.mail_outline,
    _ => Icons.mail_outline,
  };
}

class _DetailField extends StatelessWidget {
  const _DetailField({
    required this.label,
    this.value,
    this.trailing,
    this.child,
  });

  final String label;
  final String? value;
  final Widget? trailing;
  final Widget? child;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          label.toUpperCase(),
          style: context.textTheme.labelSmall?.copyWith(
            color: colors.onSurfaceVariant,
            letterSpacing: 0.8,
          ),
        ),
        AppSpacing.verticalSm,
        if (child != null)
          child!
        else
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Expanded(
                child: Text(
                  value ?? '',
                  style: context.textTheme.bodyMedium?.copyWith(
                    color: colors.onSurface,
                  ),
                ),
              ),
              ?trailing,
            ],
          ),
      ],
    );
  }
}
