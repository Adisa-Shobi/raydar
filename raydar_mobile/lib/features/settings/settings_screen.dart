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
    final colors = context.colorScheme;

    return AppScaffold(
      title: 'Settings',
      showBackButton: true,
      body: SafeArea(
        child: ListView(
          padding: EdgeInsets.all(AppSpacing.lg.w),
          children: [
            AppSpacing.verticalXl,
            Container(
              decoration: BoxDecoration(
                color: colors.surfaceContainerLowest,
                borderRadius: BorderRadius.circular(12.r),
                border: Border.all(
                  color: colors.outlineVariant.withValues(alpha: 0.15),
                ),
              ),
              child: ListTile(
                leading: const Icon(Icons.mail_outline),
                title: const Text('Manage Senders'),
                subtitle: const Text('Add, edit, or remove email senders'),
                trailing: const Icon(Icons.chevron_right),
                onTap: () => context.push(Routes.manageSenders),
              ),
            ),
            AppSpacing.verticalSm,
            Container(
              decoration: BoxDecoration(
                color: colors.surfaceContainerLowest,
                borderRadius: BorderRadius.circular(12.r),
                border: Border.all(
                  color: colors.outlineVariant.withValues(alpha: 0.15),
                ),
              ),
              child: ListTile(
                leading: const Icon(Icons.info_outline),
                title: const Text('About'),
                subtitle: const Text('Version 1.0.0'),
                trailing: const Icon(Icons.chevron_right),
                onTap: () {
                  // TODO: Implement about page
                },
              ),
            ),
          ],
        ),
      ),
    );
  }
}
