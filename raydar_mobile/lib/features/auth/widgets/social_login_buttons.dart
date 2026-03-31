import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class SocialLoginButtons extends StatelessWidget {
  const SocialLoginButtons({
    required this.onGooglePressed,
    this.isLoading = false,
    super.key,
  });

  final VoidCallback? onGooglePressed;
  final bool isLoading;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        AppSpacing.verticalLg,
        Row(
          children: [
            Expanded(
              child: Divider(
                color: context.colorScheme.primary.withValues(alpha: 0.1),
              ),
            ),
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: AppSpacing.lg),
              child: Text(
                'OR',
                style: context.textTheme.bodySmall?.copyWith(
                  color: context.colorScheme.primary.withValues(alpha: 0.3),
                  letterSpacing: 1.2,
                  fontWeight: FontWeight.w500,
                ),
              ),
            ),
            Expanded(
              child: Divider(
                color: context.colorScheme.primary.withValues(alpha: 0.1),
              ),
            ),
          ],
        ),
        AppSpacing.verticalLg,
        SizedBox(
          width: double.infinity,
          child: OutlinedButton.icon(
            onPressed: isLoading ? null : onGooglePressed,
            icon: Text(
              'G',
              style: TextStyle(fontWeight: FontWeight.w700, fontSize: 18.sp),
            ),
            label: const Text('Continue with Google'),
          ),
        ),
      ],
    );
  }
}
