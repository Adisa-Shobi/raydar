import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// Shows a confirmation bottom sheet warning the user that changing their base
/// currency will reset spending limits and alert thresholds.
///
/// Returns `true` if the user confirms, `false` if they cancel or dismiss.
Future<bool> showCurrencyChangeConfirmation({
  required BuildContext context,
  required String oldCurrency,
  required String newCurrency,
}) async {
  final colors = context.colorScheme;
  final text = context.textTheme;

  final result = await showModalBottomSheet<bool>(
    context: context,
    backgroundColor: Colors.transparent,
    isScrollControlled: true,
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
              AppSpacing.sm.h,
              AppSpacing.xl.w,
              AppSpacing.xl.h,
            ),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                // Drag handle
                Container(
                  width: 40.w,
                  height: 4.h,
                  margin: EdgeInsets.only(bottom: AppSpacing.lg.h),
                  decoration: BoxDecoration(
                    color: colors.outlineVariant.withValues(alpha: 0.4),
                    borderRadius: BorderRadius.circular(2.r),
                  ),
                ),

                SizedBox(height: AppSpacing.lg.h),

                // Icon
                Container(
                  width: 64.r,
                  height: 64.r,
                  decoration: BoxDecoration(
                    color: colors.tertiary.withValues(alpha: 0.1),
                    shape: BoxShape.circle,
                  ),
                  child: Icon(
                    Icons.currency_exchange,
                    color: colors.tertiary,
                    size: 32.r,
                  ),
                ),

                SizedBox(height: AppSpacing.lg.h),

                // Title
                Text(
                  'Change currency?',
                  style: text.titleLarge?.copyWith(
                    fontWeight: FontWeight.w700,
                    color: colors.primary,
                  ),
                ),

                SizedBox(height: AppSpacing.sm.h),

                // Description
                Padding(
                  padding: EdgeInsets.symmetric(horizontal: AppSpacing.lg.w),
                  child: RichText(
                    textAlign: TextAlign.center,
                    text: TextSpan(
                      style: text.bodyMedium?.copyWith(
                        color: colors.onSurfaceVariant,
                        height: 1.5,
                      ),
                      children: [
                        const TextSpan(text: 'Changing from '),
                        TextSpan(
                          text: oldCurrency,
                          style: TextStyle(
                            fontWeight: FontWeight.w600,
                            color: colors.primary,
                          ),
                        ),
                        const TextSpan(text: ' to '),
                        TextSpan(
                          text: newCurrency,
                          style: TextStyle(
                            fontWeight: FontWeight.w600,
                            color: colors.primary,
                          ),
                        ),
                        const TextSpan(
                          text:
                              ' will reset your spending limits and alert thresholds. You\u2019ll need to set them again in the new currency.',
                        ),
                      ],
                    ),
                  ),
                ),

                SizedBox(height: AppSpacing.xxl.h),

                // Confirm button
                SizedBox(
                  width: double.infinity,
                  child: FilledButton(
                    onPressed: () => Navigator.pop(sheetContext, true),
                    child: Text('Change to $newCurrency'),
                  ),
                ),

                SizedBox(height: AppSpacing.md.h),

                // Cancel button
                SizedBox(
                  width: double.infinity,
                  child: OutlinedButton(
                    onPressed: () => Navigator.pop(sheetContext, false),
                    child: Text('Keep $oldCurrency'),
                  ),
                ),
              ],
            ),
          ),
        ),
      );
    },
  );
  return result ?? false;
}
