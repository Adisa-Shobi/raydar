import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

class TransactionEditBottomBar extends StatelessWidget {
  const TransactionEditBottomBar({
    required this.isSaving,
    required this.hasEdits,
    required this.onCancel,
    required this.onSave,
    super.key,
  });

  final bool isSaving;
  final bool hasEdits;
  final VoidCallback onCancel;
  final VoidCallback onSave;

  @override
  Widget build(BuildContext context) {
    return SafeArea(
      child: Container(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.xl.w,
          vertical: AppSpacing.lg.h,
        ),
        decoration: BoxDecoration(
          color: context.colorScheme.surface,
          border: Border(
            top: BorderSide(
              color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
            ),
          ),
        ),
        child: Row(
          children: [
            Expanded(
              child: AppButton(
                onPressed: onCancel,
                label: 'Cancel',
                variant: AppButtonVariant.outlined,
              ),
            ),
            SizedBox(width: AppSpacing.md.w),
            Expanded(
              child: AppButton(
                onPressed: hasEdits ? onSave : null,
                label: 'Save Changes',
                variant: AppButtonVariant.filled,
                isLoading: isSaving,
              ),
            ),
          ],
        ),
      ),
    );
  }
}
