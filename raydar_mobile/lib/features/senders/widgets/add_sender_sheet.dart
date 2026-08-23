import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/validators.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

/// Bottom sheet for manually adding a sender the discovery job didn't
/// surface. Returns the entered name/email, or null if dismissed.
Future<({String name, String email})?> showAddSenderSheet(
  BuildContext context,
) {
  return showModalBottomSheet<({String name, String email})>(
    context: context,
    backgroundColor: Colors.transparent,
    isScrollControlled: true,
    useRootNavigator: true,
    builder: (_) => const _AddSenderSheet(),
  );
}

class _AddSenderSheet extends StatefulWidget {
  const _AddSenderSheet();

  @override
  State<_AddSenderSheet> createState() => _AddSenderSheetState();
}

class _AddSenderSheetState extends State<_AddSenderSheet> {
  final _nameController = TextEditingController();
  final _emailController = TextEditingController();
  bool _showHelp = false;

  bool get _isValid =>
      _nameController.text.trim().isNotEmpty &&
      Validators.isValidEmail(_emailController.text.trim());

  @override
  void dispose() {
    _nameController.dispose();
    _emailController.dispose();
    super.dispose();
  }

  void _submit() {
    Navigator.pop(context, (
      name: _nameController.text.trim(),
      email: _emailController.text.trim(),
    ));
  }

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return AppBottomSheetShell(
      child: Padding(
        padding: EdgeInsets.fromLTRB(
          AppSpacing.xl.w,
          AppSpacing.lg.h,
          AppSpacing.xl.w,
          AppSpacing.xl.h + MediaQuery.of(context).viewInsets.bottom,
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const Center(child: DragHandle()),
            AppSpacing.verticalLg,
            Text(
              'Add a sender',
              textAlign: TextAlign.center,
              style: text.titleLarge?.copyWith(
                fontWeight: FontWeight.w700,
                color: colors.primary,
              ),
            ),
            AppSpacing.verticalXl,
            AppTextField(
              controller: _nameController,
              label: 'Service name',
              hint: 'e.g. Standard Chartered',
              onChanged: (_) => setState(() {}),
            ),
            AppSpacing.verticalLg,
            AppTextField(
              controller: _emailController,
              label: 'Alert email address',
              hint: 'e.g. alerts@stanchart.com',
              keyboardType: TextInputType.emailAddress,
              onChanged: (_) => setState(() {}),
            ),
            AppSpacing.verticalMd,
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                onPressed: () => setState(() => _showHelp = !_showHelp),
                icon: Icon(
                  _showHelp ? Icons.expand_less : Icons.expand_more,
                  size: 16.r,
                  color: AppColors.accentBlue,
                ),
                label: Text(
                  'How do I find this?',
                  style: text.bodySmall?.copyWith(color: AppColors.accentBlue),
                ),
              ),
            ),
            if (_showHelp) ...[
              AppSpacing.verticalSm,
              Text(
                "Open a recent alert from your bank and check who it's "
                'from. That address is what goes here.',
                style: text.bodySmall?.copyWith(color: colors.onSurfaceVariant),
              ),
            ],
            AppSpacing.verticalXxl,
            SizedBox(
              width: double.infinity,
              child: AppButton(
                label: 'Add sender',
                onPressed: _isValid ? _submit : null,
              ),
            ),
          ],
        ),
      ),
    );
  }
}
