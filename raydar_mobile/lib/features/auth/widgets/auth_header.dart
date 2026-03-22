import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class AuthHeader extends StatelessWidget {
  const AuthHeader({required this.title, required this.subtitle, super.key});

  final String title;
  final String subtitle;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        AppSpacing.verticalXxxl,
        Image.asset('assets/images/logo.png', width: 48.r, height: 48.r),
        AppSpacing.verticalXl,
        Text(
          title,
          style: GoogleFonts.inter(
            fontSize: 30.sp,
            fontWeight: FontWeight.w700,
            letterSpacing: -0.75,
            color: context.colorScheme.primary,
          ),
          textAlign: TextAlign.center,
        ),
        AppSpacing.verticalSm,
        Text(
          subtitle,
          style: context.textTheme.bodyMedium?.copyWith(
            color: context.colorScheme.primary.withValues(alpha: 0.6),
          ),
          textAlign: TextAlign.center,
        ),
        AppSpacing.verticalXxl,
      ],
    );
  }
}
