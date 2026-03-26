import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:skeletonizer/skeletonizer.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// Shimmer loading skeleton for the dashboard, using the same
/// Skeletonizer pattern as onboarding's ConnectedAccountsList.
class DashboardSkeleton extends StatelessWidget {
  const DashboardSkeleton({super.key});

  @override
  Widget build(BuildContext context) {
    return Skeletonizer(
      enabled: true,
      child: SingleChildScrollView(
        physics: const NeverScrollableScrollPhysics(),
        child: Padding(
          padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(height: AppSpacing.xl.h),
              // Spending hero placeholder
              Text('MONTHLY SPENDING', style: context.textTheme.labelSmall),
              SizedBox(height: AppSpacing.sm.h),
              Text('\$0,000.00', style: context.textTheme.displayLarge),
              SizedBox(height: AppSpacing.xs.h),
              Text(
                'Compared to last month',
                style: context.textTheme.bodySmall,
              ),
              SizedBox(height: AppSpacing.xl.h),
              // Allocation placeholder
              Text('ALLOCATION', style: context.textTheme.labelSmall),
              SizedBox(height: AppSpacing.lg.h),
              Container(
                height: 48.h,
                decoration: BoxDecoration(
                  color: context.colorScheme.surfaceContainerHigh,
                  borderRadius: BorderRadius.circular(12),
                ),
              ),
              SizedBox(height: AppSpacing.xxl.h),
              // Recent activity placeholder
              Text('Recent Activity', style: context.textTheme.titleMedium),
              SizedBox(height: AppSpacing.lg.h),
              ...List.generate(4, (_) => _buildTransactionPlaceholder(context)),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildTransactionPlaceholder(BuildContext context) {
    return Padding(
      padding: EdgeInsets.only(bottom: AppSpacing.xl.h),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('Merchant Name', style: context.textTheme.bodyLarge),
                SizedBox(height: 2.h),
                Text('Category', style: context.textTheme.bodySmall),
              ],
            ),
          ),
          Text('\$00.00', style: context.textTheme.bodyLarge),
        ],
      ),
    );
  }
}
