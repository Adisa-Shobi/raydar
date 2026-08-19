import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/features/onboarding/widgets/step_indicator.dart';

class OnboardingStepHeader extends StatelessWidget {
  const OnboardingStepHeader({
    this.onBack,
    required this.step,
    this.total = 4,
    super.key,
  });

  /// Null on the flow's first step, which has nowhere to go back to.
  final VoidCallback? onBack;
  final int step;
  final int total;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Visibility(
          visible: onBack != null,
          maintainSize: true,
          maintainAnimation: true,
          maintainState: true,
          child: IconButton(
            onPressed: onBack,
            icon: Icon(Icons.arrow_back, color: context.colorScheme.onSurface),
          ),
        ),
        const Spacer(),
        StepIndicator(current: step, total: total),
        const Spacer(),
        SizedBox(width: AppSpacing.xl.w),
      ],
    );
  }
}
