import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:pinput/pinput.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class OtpInputField extends StatelessWidget {
  const OtpInputField({
    required this.onCompleted,
    this.onChanged,
    this.controller,
    this.length = 6,
    this.enabled = true,
    super.key,
  });

  final void Function(String code) onCompleted;
  final void Function(String value)? onChanged;
  final TextEditingController? controller;
  final int length;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final defaultTheme = PinTheme(
      width: 48.w,
      height: 56.h,
      textStyle: context.textTheme.headlineMedium?.copyWith(
        color: context.colorScheme.primary,
        fontWeight: FontWeight.w600,
      ),
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(AppSpacing.sm.r),
        border: Border.all(
          color: context.colorScheme.outline.withValues(alpha: 0.3),
        ),
      ),
    );

    final focusedTheme = defaultTheme.copyWith(
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(AppSpacing.sm.r),
        border: Border.all(color: AppColors.accentBlue, width: 1.5),
      ),
    );

    final disabledTheme = defaultTheme.copyWith(
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(AppSpacing.sm.r),
        border: Border.all(
          color: context.colorScheme.outline.withValues(alpha: 0.15),
        ),
      ),
    );

    return Pinput(
      length: length,
      enabled: enabled,
      controller: controller,
      onCompleted: onCompleted,
      onChanged: onChanged,
      keyboardType: TextInputType.number,
      inputFormatters: [FilteringTextInputFormatter.digitsOnly],
      defaultPinTheme: defaultTheme,
      focusedPinTheme: focusedTheme,
      disabledPinTheme: disabledTheme,
      separatorBuilder: (index) => SizedBox(width: AppSpacing.sm.w),
    );
  }
}
