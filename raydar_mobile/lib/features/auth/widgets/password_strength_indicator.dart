import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/features/auth/models/password_strength.dart';

class PasswordStrengthIndicator extends StatelessWidget {
  const PasswordStrengthIndicator({required this.strength, super.key});

  final PasswordStrength strength;

  @override
  Widget build(BuildContext context) {
    if (strength == PasswordStrength.none) return const SizedBox.shrink();

    final (filledCount, color, label) = switch (strength) {
      PasswordStrength.none => (0, Colors.transparent, ''),
      PasswordStrength.weak => (1, context.colorScheme.error, 'Weak'),
      PasswordStrength.medium => (2, AppColors.accentBlue, 'Medium Strength'),
      PasswordStrength.strong => (3, context.colorScheme.tertiary, 'Strong'),
    };

    return Padding(
      padding: const EdgeInsets.only(top: AppSpacing.sm),
      child: Padding(
        padding: EdgeInsets.symmetric(horizontal: 4.w),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                for (int i = 0; i < 3; i++) ...[
                  if (i > 0) AppSpacing.horizontalXs,
                  Expanded(
                    child: Container(
                      height: 6.h,
                      decoration: BoxDecoration(
                        color: i < filledCount
                            ? color
                            : context.colorScheme.primary.withValues(
                                alpha: 0.1,
                              ),
                        borderRadius: BorderRadius.circular(12),
                      ),
                    ),
                  ),
                ],
              ],
            ),
            SizedBox(height: 6.h),
            Text(
              label.toUpperCase(),
              style: context.textTheme.labelSmall?.copyWith(
                color: color,
                fontSize: 10.sp,
                fontWeight: FontWeight.w700,
                letterSpacing: 0.5,
              ),
            ),
          ],
        ),
      ),
    );
  }
}
