import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/features/onboarding/widgets/step_indicator.dart';

class OnboardingStepHeader extends StatelessWidget {
  const OnboardingStepHeader({
    required this.onBack,
    required this.step,
    this.total = 4,
    super.key,
  });

  final VoidCallback onBack;
  final int step;
  final int total;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        GestureDetector(
          onTap: onBack,
          child: Icon(Icons.arrow_back, color: context.colorScheme.onSurface),
        ),
        const Spacer(),
        StepIndicator(current: step, total: total),
        const Spacer(),
        SizedBox(width: AppSpacing.xl.w),
      ],
    );
  }
}
