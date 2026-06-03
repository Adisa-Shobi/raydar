import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// Left-aligned hero title (with an optional subtitle) shared by the PIN
/// screens, so the title treatment lives in one place.
class PinScreenHeader extends StatelessWidget {
  const PinScreenHeader({
    required this.title,
    this.subtitle,
    this.centered = false,
    super.key,
  });

  final String title;
  final String? subtitle;

  /// Center-align the title/subtitle (create + change-PIN). Default left-aligns
  /// for the unlock screen.
  final bool centered;

  @override
  Widget build(BuildContext context) {
    final textAlign = centered ? TextAlign.center : TextAlign.start;
    return Column(
      crossAxisAlignment: centered
          ? CrossAxisAlignment.center
          : CrossAxisAlignment.start,
      children: [
        Text(
          title,
          textAlign: textAlign,
          style: context.textTheme.headlineMedium?.copyWith(
            color: context.colorScheme.primary,
            // Centered headers (create/change) use the mockup's tighter 26sp so
            // longer, wrapping titles don't read oversized; the left-aligned
            // unlock header ("Welcome back") keeps the 30sp hero treatment.
            fontSize: centered ? 26.sp : 30.sp,
            fontWeight: FontWeight.w700,
            letterSpacing: centered ? -0.5 : -0.75,
            height: centered ? 1.15 : 1.1,
          ),
        ),
        if (subtitle case final subtitle?) ...[
          SizedBox(height: AppSpacing.sm.h),
          Text(
            subtitle,
            textAlign: textAlign,
            style: context.textTheme.bodyLarge?.copyWith(
              color: context.colorScheme.onSurfaceVariant,
              fontSize: 15.sp,
            ),
          ),
        ],
      ],
    );
  }
}
