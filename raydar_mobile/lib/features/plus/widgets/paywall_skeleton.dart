import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// Placeholder shown while offerings load — keeps the sheet structure (hero,
/// feature card, plan rows) so the loaded state doesn't jump.
class PaywallSkeleton extends StatelessWidget {
  const PaywallSkeleton({super.key});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.lg.w),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          AppSpacing.verticalSm,
          Row(
            children: [
              _Box(w: 44, h: 44, r: 10),
              AppSpacing.horizontalMd,
              _Box(w: 120, h: 18),
            ],
          ),
          AppSpacing.verticalLg,
          _Box(w: 240, h: 24),
          AppSpacing.verticalSm,
          _Box(w: 200, h: 14),
          AppSpacing.verticalXl,
          Container(
            width: double.infinity,
            padding: EdgeInsets.all(AppSpacing.lg.w),
            decoration: BoxDecoration(
              color: context.colorScheme.surfaceContainerLowest,
              borderRadius: BorderRadius.circular(16.r),
            ),
            child: Column(
              children: [
                for (var i = 0; i < 4; i++) ...[
                  if (i > 0) AppSpacing.verticalLg,
                  Row(
                    children: [
                      _Box(w: 22, h: 22, r: 6),
                      AppSpacing.horizontalLg,
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            _Box(w: 140, h: 14),
                            SizedBox(height: AppSpacing.xs.h),
                            _Box(w: 200, h: 12),
                          ],
                        ),
                      ),
                    ],
                  ),
                ],
              ],
            ),
          ),
          AppSpacing.verticalXl,
          _Box(w: double.infinity, h: 70, r: 12),
          AppSpacing.verticalSm,
          _Box(w: double.infinity, h: 62, r: 12),
        ],
      ),
    );
  }
}

class _Box extends StatelessWidget {
  const _Box({required this.w, required this.h, this.r = 7});

  final double w;
  final double h;
  final double r;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: w == double.infinity ? double.infinity : w.w,
      height: h.h,
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(r.r),
      ),
    );
  }
}
