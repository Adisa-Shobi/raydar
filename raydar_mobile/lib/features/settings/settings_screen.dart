import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

class SettingsScreen extends StatelessWidget {
  const SettingsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Settings',
      showBackButton: true,
      body: SafeArea(
        child: ListView(
          padding: EdgeInsets.all(AppSpacing.lg.w),
          children: [
            AppSpacing.verticalXl,
            _SettingsItem(
              icon: Icons.notifications_outlined,
              title: 'Notifications',
              subtitle: 'Weekly briefs, spending alerts, thresholds',
              onTap: () => context.push(Routes.notificationSettings),
            ),
            AppSpacing.verticalSm,
            _SettingsItem(
              icon: Icons.currency_exchange_outlined,
              title: 'Currency & Display',
              subtitle: 'Base currency, date format, timezone',
              onTap: () => context.push(Routes.currencyDisplaySettings),
            ),
            AppSpacing.verticalSm,
            _SettingsItem(
              icon: Icons.mail_outline,
              title: 'Manage Senders',
              subtitle: 'Add, edit, or remove email senders',
              onTap: () => context.push(Routes.manageSenders),
            ),
            AppSpacing.verticalSm,
            _SettingsItem(
              icon: Icons.info_outline,
              title: 'About',
              subtitle: 'Version 1.0.0',
              onTap: () {},
            ),
          ],
        ),
      ),
    );
  }
}

class _SettingsItem extends StatelessWidget {
  const _SettingsItem({
    required this.icon,
    required this.title,
    required this.subtitle,
    required this.onTap,
  });

  final IconData icon;
  final String title;
  final String subtitle;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Container(
      decoration: BoxDecoration(
        color: colors.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(12.r),
        border: Border.all(
          color: colors.outlineVariant.withValues(alpha: 0.15),
        ),
      ),
      child: ListTile(
        leading: Icon(icon),
        title: Text(title),
        subtitle: Text(subtitle),
        trailing: const Icon(Icons.chevron_right),
        onTap: onTap,
      ),
    );
  }
}
