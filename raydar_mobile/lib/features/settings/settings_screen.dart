import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/config/app_config.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/initials.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';
import 'package:url_launcher/url_launcher.dart';

class SettingsScreen extends StatelessWidget {
  const SettingsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      body: BlocBuilder<AuthCubit, AuthState>(
        builder: (context, state) {
          return ListView(
            padding: EdgeInsets.symmetric(
              horizontal: AppSpacing.lg.w,
              vertical: AppSpacing.xl.h,
            ),
            children: [
              _ProfileCard(
                email: state.userEmail ?? '',
                provider: state.user?.provider ?? '',
              ),
              AppSpacing.verticalXl,
              const SectionLabel('Account'),
              AppSpacing.verticalSm,
              _MoreMenuGroup(
                children: [
                  _MoreMenuItem(
                    title: 'Account & Profile',
                    onTap: () => context.push(Routes.accountProfile),
                  ),
                  _MoreMenuItem(
                    title: 'Connected Accounts',
                    onTap: () => context.push(Routes.connectedAccounts),
                  ),
                ],
              ),
              AppSpacing.verticalXl,
              const SectionLabel('Preferences'),
              AppSpacing.verticalSm,
              _MoreMenuGroup(
                children: [
                  _MoreMenuItem(
                    title: 'Currency & Display',
                    onTap: () => context.push(Routes.currencyDisplaySettings),
                  ),
                  _MoreMenuItem(
                    title: 'Notifications',
                    onTap: () => context.push(Routes.notificationSettings),
                  ),
                ],
              ),
              AppSpacing.verticalXl,
              const SectionLabel('Senders'),
              AppSpacing.verticalSm,
              _MoreMenuGroup(
                children: [
                  _MoreMenuItem(
                    title: 'Manage Senders',
                    onTap: () => context.push(Routes.manageSenders),
                  ),
                  _MoreMenuItem(
                    title: 'Template Library',
                    onTap: () => context.push(Routes.templateLibrary),
                  ),
                ],
              ),
              AppSpacing.verticalXl,
              const SectionLabel('About'),
              AppSpacing.verticalSm,
              _MoreMenuGroup(
                children: [
                  _MoreMenuItem(
                    title: 'Privacy Policy',
                    onTap: () => _launchUrl(AppConfig.privacyUrl),
                  ),
                  _MoreMenuItem(
                    title: 'Terms of Service',
                    onTap: () => _launchUrl(AppConfig.termsUrl),
                  ),
                  const _MoreMenuItem(
                    title: 'App Version',
                    trailing: Text('0.1.0'),
                  ),
                ],
              ),
              AppSpacing.verticalXl,
              SizedBox(
                width: double.infinity,
                child: FilledButton(
                  onPressed: state.status == AuthStatus.loggingOut
                      ? null
                      : () => _showLogoutSheet(context),
                  style: FilledButton.styleFrom(
                    backgroundColor: context.colorScheme.error.withValues(
                      alpha: 0.1,
                    ),
                    foregroundColor: context.colorScheme.error,
                  ),
                  child: state.status == AuthStatus.loggingOut
                      ? SizedBox(
                          width: 20.r,
                          height: 20.r,
                          child: CircularProgressIndicator(
                            strokeWidth: 2,
                            color: context.colorScheme.error,
                          ),
                        )
                      : const Text('Log Out'),
                ),
              ),
              SizedBox(height: BottomNavBar.navBarClearance.h),
            ],
          );
        },
      ),
    );
  }
}

Future<void> _launchUrl(String url) async {
  final uri = Uri.tryParse(url);
  if (uri != null && uri.hasScheme) {
    await launchUrl(uri, mode: LaunchMode.externalApplication);
  }
}

Future<void> _showLogoutSheet(BuildContext context) async {
  final colors = context.colorScheme;
  final text = context.textTheme;

  final confirmed = await showModalBottomSheet<bool>(
    context: context,
    backgroundColor: Colors.transparent,
    isScrollControlled: true,
    useRootNavigator: true,
    builder: (sheetContext) {
      return Container(
        decoration: BoxDecoration(
          color: colors.surfaceContainerLowest,
          borderRadius: BorderRadius.vertical(top: Radius.circular(32.r)),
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
              children: [
                const DragHandle(),

                AppSpacing.verticalLg,

                // Icon
                Container(
                  width: 64.r,
                  height: 64.r,
                  decoration: BoxDecoration(
                    color: colors.error.withValues(alpha: 0.1),
                    shape: BoxShape.circle,
                  ),
                  child: Icon(
                    Icons.logout_rounded,
                    color: colors.error,
                    size: 32.r,
                  ),
                ),

                AppSpacing.verticalLg,

                // Title
                Text(
                  'Log out?',
                  style: text.titleLarge?.copyWith(
                    fontWeight: FontWeight.w700,
                    color: colors.primary,
                  ),
                ),

                AppSpacing.verticalSm,

                // Description
                Text(
                  'You will need to sign in again to access your account.',
                  textAlign: TextAlign.center,
                  style: text.bodyMedium?.copyWith(
                    color: colors.onSurfaceVariant,
                    height: 1.5,
                  ),
                ),

                AppSpacing.verticalXxl,

                // Confirm button
                SizedBox(
                  width: double.infinity,
                  child: FilledButton(
                    onPressed: () => Navigator.pop(sheetContext, true),
                    style: FilledButton.styleFrom(
                      backgroundColor: colors.error,
                      foregroundColor: colors.onError,
                    ),
                    child: const Text('Log Out'),
                  ),
                ),

                AppSpacing.verticalMd,

                // Cancel button
                SizedBox(
                  width: double.infinity,
                  child: OutlinedButton(
                    onPressed: () => Navigator.pop(sheetContext, false),
                    child: const Text('Cancel'),
                  ),
                ),
              ],
            ),
          ),
        ),
      );
    },
  );

  if (confirmed == true && context.mounted) {
    context.read<AuthCubit>().logout();
  }
}

class _ProfileCard extends StatelessWidget {
  const _ProfileCard({required this.email, required this.provider});

  final String email;
  final String provider;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Container(
      padding: EdgeInsets.all(AppSpacing.lg.w),
      decoration: BoxDecoration(
        color: colors.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(
          color: colors.outlineVariant.withValues(alpha: 0.15),
        ),
      ),
      child: Row(
        children: [
          Container(
            width: 56.r,
            height: 56.r,
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              color: colors.primary.withValues(alpha: 0.05),
            ),
            child: Center(
              child: Text(
                extractInitials(email),
                style: context.textTheme.titleMedium?.copyWith(
                  color: colors.primary,
                ),
              ),
            ),
          ),
          AppSpacing.horizontalLg,
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  email,
                  style: context.textTheme.bodyLarge?.copyWith(
                    color: colors.primary,
                  ),
                ),
                AppSpacing.verticalXs,
                Text(
                  'Signed in with ${_formatProvider(provider)}',
                  style: context.textTheme.bodySmall?.copyWith(
                    color: colors.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  String _formatProvider(String provider) {
    if (provider.isEmpty) return 'email';
    return provider[0].toUpperCase() + provider.substring(1);
  }
}

class _MoreMenuGroup extends StatelessWidget {
  const _MoreMenuGroup({required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Container(
      clipBehavior: Clip.antiAlias,
      decoration: BoxDecoration(
        color: colors.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(
          color: colors.outlineVariant.withValues(alpha: 0.15),
        ),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          for (int i = 0; i < children.length; i++) ...[
            children[i],
            if (i < children.length - 1)
              Container(
                height: 0.5,
                margin: EdgeInsets.only(left: AppSpacing.xl.w),
                color: colors.outlineVariant.withValues(alpha: 0.15),
              ),
          ],
        ],
      ),
    );
  }
}

class _MoreMenuItem extends StatelessWidget {
  const _MoreMenuItem({required this.title, this.onTap, this.trailing});

  final String title;
  final VoidCallback? onTap;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return InkWell(
      onTap: onTap,
      child: Padding(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.xl.w,
          vertical: AppSpacing.lg.h,
        ),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Text(
              title,
              style: context.textTheme.bodyMedium?.copyWith(
                color: colors.onSurface,
              ),
            ),
            if (trailing != null)
              DefaultTextStyle(
                style: context.textTheme.bodyMedium!.copyWith(
                  color: colors.onSurfaceVariant,
                ),
                child: trailing!,
              )
            else if (onTap != null)
              Icon(
                Icons.chevron_right,
                size: 20.r,
                color: colors.onSurfaceVariant,
              ),
          ],
        ),
      ),
    );
  }
}
