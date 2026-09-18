import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/config/app_config.dart';
import 'package:raydar_mobile/core/config/app_links.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags_service.dart';
import 'package:raydar_mobile/core/feature_flags/flag.dart';
import 'package:raydar_mobile/core/routing/routes.dart' show SettingsRoutes;
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_cubit.dart';
import 'package:raydar_mobile/features/plus/plus.dart';
import 'package:raydar_mobile/features/settings/widgets/widgets.dart';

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
              ProfileCard(
                name: state.userName ?? 'User',
                email: state.userEmail ?? '',
              ),
              AppSpacing.verticalXl,
              if (sl<FeatureFlagsService>().isEnabled(Flag.plusPaywall)) ...[
                const PlusSettingsEntry(),
                AppSpacing.verticalXl,
              ],
              const SectionLabel('Account'),
              AppSpacing.verticalSm,
              MoreMenuGroup(
                children: [
                  MoreMenuItem(
                    title: 'Account & Profile',
                    onTap: () => context.push(SettingsRoutes.accountProfile),
                  ),
                ],
              ),
              AppSpacing.verticalXl,
              const SectionLabel('Email & Banks'),
              AppSpacing.verticalSm,
              MoreMenuGroup(
                children: [
                  MoreMenuItem(
                    title: 'Email',
                    onTap: () => context.push(SettingsRoutes.connectedAccounts),
                  ),
                  MoreMenuItem(
                    title: 'Manage Banks',
                    onTap: () => context.push(SettingsRoutes.manageSenders),
                  ),
                  if (sl<FeatureFlagsService>().isEnabled(Flag.submitNewBank))
                    MoreMenuItem(
                      title: 'Requested Banks',
                      onTap: () => context.push(SettingsRoutes.mySubmissions),
                    ),
                ],
              ),
              AppSpacing.verticalXl,
              const SectionLabel('Preferences'),
              AppSpacing.verticalSm,
              MoreMenuGroup(
                children: [
                  MoreMenuItem(
                    title: 'Currency & Display',
                    onTap: () =>
                        context.push(SettingsRoutes.currencyDisplaySettings),
                  ),
                  MoreMenuItem(
                    title: 'Notifications',
                    onTap: () =>
                        context.push(SettingsRoutes.notificationSettings),
                  ),
                ],
              ),
              AppSpacing.verticalXl,
              if (supportsSiriShortcut) ...[
                const SectionLabel('Quick logging'),
                AppSpacing.verticalSm,
                MoreMenuGroup(
                  children: [
                    MoreMenuItem(
                      title: 'Log spend with Siri',
                      onTap: () => launchAppLink(AppConfig.logSpendShortcut),
                    ),
                  ],
                ),
                AppSpacing.verticalXl,
              ],
              if (context.watch<LockCubit>().state.hasPin) ...[
                const SectionLabel('Security'),
                AppSpacing.verticalSm,
                MoreMenuGroup(
                  children: [
                    MoreMenuItem(
                      title: 'Change PIN',
                      onTap: () => context.push(SettingsRoutes.changePin),
                    ),
                  ],
                ),
                AppSpacing.verticalXl,
              ],
              const SectionLabel('About'),
              AppSpacing.verticalSm,
              MoreMenuGroup(
                children: [
                  MoreMenuItem(
                    title: 'Privacy Policy',
                    onTap: () => launchAppLink(AppConfig.privacyUrl),
                  ),
                  MoreMenuItem(
                    title: 'Terms of Service',
                    onTap: () => launchAppLink(AppConfig.termsUrl),
                  ),
                  const MoreMenuItem(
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

Future<void> _showLogoutSheet(BuildContext context) async {
  final confirmed = await showConfirmationSheet(
    context: context,
    icon: Icons.logout_rounded,
    title: 'Log out?',
    message: 'You will need to sign in again to access your account.',
    confirmLabel: 'Log Out',
  );

  if (confirmed && context.mounted) {
    unawaited(context.read<AuthCubit>().logout());
  }
}
