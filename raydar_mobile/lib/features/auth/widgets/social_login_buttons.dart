import 'package:flutter/foundation.dart';

import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class SocialLoginButtons extends StatelessWidget {
  const SocialLoginButtons({
    required this.onSocialPressed,
    this.isLoading = false,
    super.key,
  });

  final void Function(SocialProvider) onSocialPressed;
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
        Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            _buildSquareButton(
              context: context,
              icon: Image.asset(
                'assets/images/google_logo.png',
                width: 24.w,
                height: 24.h,
              ),
              onPressed: isLoading
                  ? null
                  : () => onSocialPressed(SocialProvider.google),
            ),
            if (defaultTargetPlatform == TargetPlatform.iOS) ...[
              SizedBox(width: 16.w),
              _buildSquareButton(
                context: context,
                icon: Icon(
                  Icons.apple,
                  size: 28.sp,
                  color: context.colorScheme.onSurface,
                ),
                onPressed: isLoading
                    ? null
                    : () => onSocialPressed(SocialProvider.apple),
              ),
            ],
          ],
        ),
      ],
    );
  }

  Widget _buildSquareButton({
    required BuildContext context,
    required Widget icon,
    required VoidCallback? onPressed,
  }) {
    return SizedBox(
      width: 60.w,
      height: 60.h,
      child: OutlinedButton(
        onPressed: onPressed,
        style: OutlinedButton.styleFrom(
          padding: EdgeInsets.zero,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(12.r),
          ),
          side: BorderSide(
            color: context.colorScheme.outline.withValues(alpha: 0.3),
            width: 1,
          ),
        ),
        child: icon,
      ),
    );
  }
}
