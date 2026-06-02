import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';

import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_typography.dart';

class AppTheme {
  AppTheme._();

  static ThemeData get light => ThemeData(
    useMaterial3: true,
    colorScheme: AppColors.light,
    textTheme: AppTypography.textTheme,
    inputDecorationTheme: _inputDecorationTheme(AppColors.light),
    filledButtonTheme: _filledButtonTheme(AppColors.light),
    outlinedButtonTheme: _outlinedButtonTheme(AppColors.light),
  );

  static InputDecorationTheme _inputDecorationTheme(ColorScheme colors) {
    final borderRadius = BorderRadius.circular(8);
    final noBorder = OutlineInputBorder(
      borderRadius: borderRadius,
      borderSide: BorderSide.none,
    );

    return InputDecorationTheme(
      filled: true,
      fillColor: colors.surfaceContainerHigh,
      border: noBorder,
      enabledBorder: noBorder,
      // No focus outline — fields stay flat-filled like the design. Errors
      // still get a red border for validation feedback.
      focusedBorder: noBorder,
      errorBorder: OutlineInputBorder(
        borderRadius: borderRadius,
        borderSide: BorderSide(color: colors.error),
      ),
      focusedErrorBorder: OutlineInputBorder(
        borderRadius: borderRadius,
        borderSide: BorderSide(color: colors.error),
      ),
      hintStyle: TextStyle(
        fontSize: 15.sp,
        color: colors.primary.withValues(alpha: 0.4),
        letterSpacing: 0,
      ),
      contentPadding: EdgeInsets.symmetric(horizontal: 14.w, vertical: 16.h),
    );
  }

  static FilledButtonThemeData _filledButtonTheme(ColorScheme colors) {
    return FilledButtonThemeData(
      style: FilledButton.styleFrom(
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
        padding: EdgeInsets.symmetric(vertical: 16.h, horizontal: 24.w),
        textStyle: TextStyle(fontSize: 16.sp, fontWeight: FontWeight.w500),
        disabledBackgroundColor: colors.primary.withValues(alpha: 0.2),
        disabledForegroundColor: colors.primary.withValues(alpha: 0.4),
      ),
    );
  }

  static OutlinedButtonThemeData _outlinedButtonTheme(ColorScheme colors) {
    return OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
        padding: EdgeInsets.symmetric(vertical: 16.h, horizontal: 24.w),
        backgroundColor: Colors.white,
        side: BorderSide(color: colors.primary.withValues(alpha: 0.1)),
        textStyle: TextStyle(fontSize: 16.sp, fontWeight: FontWeight.w500),
      ),
    );
  }
}
