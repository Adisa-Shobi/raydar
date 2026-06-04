import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/radar_sweep.dart';

/// Activating (polling server truth) and the pending-approval variant share one
/// posture — never an error. Pending is dismissible; activating is not.
class ConfirmActivating extends StatelessWidget {
  const ConfirmActivating({this.pending = false, super.key});

  final bool pending;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final title = pending ? 'Waiting for approval' : 'Setting up your Plus…';
    final body = pending
        ? "We'll unlock Plus the moment it clears. You can close this — "
              'nothing more to do.'
        : "We're confirming your subscription with the store. This only takes "
              'a moment.';

    return Center(
      child: Padding(
        padding: EdgeInsets.symmetric(horizontal: AppSpacing.xxl.w),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Semantics(
              label: title,
              child: RadarSweep(size: 180.r),
            ),
            AppSpacing.verticalXl,
            Text(
              title,
              textAlign: TextAlign.center,
              style: context.textTheme.titleLarge?.copyWith(
                color: colors.primary,
                fontWeight: FontWeight.w700,
                letterSpacing: -0.3,
              ),
            ),
            AppSpacing.verticalMd,
            Text(
              body,
              textAlign: TextAlign.center,
              style: context.textTheme.bodyMedium?.copyWith(
                color: colors.onSurfaceVariant,
                height: 1.55,
              ),
            ),
          ],
        ),
      ),
    );
  }
}
