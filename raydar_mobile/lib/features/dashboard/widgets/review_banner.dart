import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class ReviewBanner extends StatelessWidget {
  const ReviewBanner({required this.reviewCount, super.key});

  final int reviewCount;

  @override
  Widget build(BuildContext context) {
    if (reviewCount <= 0) return const SizedBox.shrink();

    return GestureDetector(
      onTap: () => context.push(Routes.transactionReview),
      child: Container(
        margin: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.lg.w,
          vertical: AppSpacing.md.h,
        ),
        decoration: BoxDecoration(
          color: AppColors.confidenceMedium.withValues(alpha: 0.08),
          borderRadius: BorderRadius.circular(12.r),
          border: Border.all(
            color: AppColors.confidenceMedium.withValues(alpha: 0.2),
          ),
        ),
        child: Row(
          children: [
            Icon(
              Icons.warning_amber_rounded,
              size: 20.r,
              color: AppColors.confidenceMedium,
            ),
            SizedBox(width: AppSpacing.sm.w),
            Expanded(
              child: Text(
                '$reviewCount ${reviewCount == 1 ? 'item needs' : 'items need'} review',
                style: context.textTheme.bodyMedium?.copyWith(
                  color: context.colorScheme.onSurface,
                ),
              ),
            ),
            Text(
              'Review Now',
              style: context.textTheme.bodyMedium?.copyWith(
                fontWeight: FontWeight.w600,
                color: AppColors.confidenceMedium,
              ),
            ),
            SizedBox(width: AppSpacing.xs.w),
            Icon(
              Icons.arrow_forward,
              size: 16.r,
              color: AppColors.confidenceMedium,
            ),
          ],
        ),
      ),
    );
  }
}
