import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:raydar_mobile/core/config/config.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/currency_formatter.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/dashboard/widgets/allocation_bar.dart';
import 'package:raydar_mobile/features/dashboard/widgets/spending_hero.dart';

class EmptyDashboard extends StatelessWidget {
  const EmptyDashboard({
    required this.onAddSender,
    required this.currencySymbol,
    this.decimalPlaces = 2,
    super.key,
  });

  final VoidCallback onAddSender;
  final String currencySymbol;
  final int decimalPlaces;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        // Monthly Spending — zero state
        Padding(
          padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(height: AppSpacing.xxxl.h),
              const SectionLabel('Monthly Spending'),
              SizedBox(height: AppSpacing.sm.h),
              Text(
                formatCurrency(
                  Decimal.zero,
                  symbol: currencySymbol,
                  decimalDigits: decimalPlaces,
                ),
                style: GoogleFonts.inter(
                  fontSize: SpendingHero.heroFontSize.sp,
                  fontWeight: FontWeight.w500,
                  letterSpacing: -1.5,
                  color: context.colorScheme.primary.withValues(alpha: 0.2),
                ),
              ),
              SizedBox(height: AppSpacing.xs.h),
              Text(
                'Connect an account to get started',
                style: context.textTheme.bodySmall?.copyWith(
                  color: context.colorScheme.onSurfaceVariant.withValues(
                    alpha: 0.8,
                  ),
                ),
              ),
            ],
          ),
        ),
        SizedBox(height: AppSpacing.xl.h),
        // Allocation — empty stacked bar
        Padding(
          padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const SectionLabel('Allocation'),
              SizedBox(height: AppSpacing.lg.h),
              Container(
                height: AllocationBar.barHeight.h,
                width: double.infinity,
                decoration: BoxDecoration(
                  color: context.colorScheme.surfaceContainerHigh,
                  borderRadius: BorderRadius.circular(AllocationBar.barRadius),
                ),
                alignment: Alignment.center,
                child: Text(
                  'No data yet',
                  style: context.textTheme.bodySmall?.copyWith(
                    color: context.colorScheme.onSurfaceVariant.withValues(
                      alpha: 0.4,
                    ),
                    fontStyle: FontStyle.italic,
                  ),
                ),
              ),
            ],
          ),
        ),
        SizedBox(height: AppSpacing.xl.h),
        // Empty illustration + CTA
        Padding(
          padding: EdgeInsets.symmetric(horizontal: AppSpacing.xxl.w),
          child: Column(
            children: [
              SizedBox(height: AppSpacing.lg.h),
              // Composite icon illustration
              SizedBox(
                width: 128.r,
                height: 128.r,
                child: Stack(
                  alignment: Alignment.center,
                  children: [
                    // Pulsing circle background
                    _PulsingCircle(
                      size: 128.r,
                      color: AppColors.accentBlue.withValues(alpha: 0.05),
                    ),
                    // Main icon
                    Icon(
                      Icons.account_balance_outlined,
                      size: 56.r,
                      color: AppColors.accentBlue.withValues(alpha: 0.2),
                    ),
                    // Sync icon — top right
                    Positioned(
                      right: 16.r,
                      top: 20.r,
                      child: Icon(
                        Icons.sync_alt_rounded,
                        size: 28.r,
                        color: AppColors.accentBlue.withValues(alpha: 0.4),
                      ),
                    ),
                    // Receipt icon — bottom left
                    Positioned(
                      left: 16.r,
                      bottom: 24.r,
                      child: Icon(
                        Icons.receipt_long_outlined,
                        size: 32.r,
                        color: AppColors.accentBlue.withValues(alpha: 0.3),
                      ),
                    ),
                  ],
                ),
              ),
              SizedBox(height: AppSpacing.xl.h),
              Text(
                'No transactions yet',
                style: context.textTheme.titleLarge?.copyWith(
                  fontWeight: FontWeight.w600,
                  color: context.colorScheme.primary,
                ),
              ),
              SizedBox(height: AppSpacing.sm.h),
              SizedBox(
                width: 280.w,
                child: Text(
                  supportsSiriShortcut
                      ? 'Connect your first email or account, or log a spend '
                            'straight from the Shortcuts app — no need to '
                            'open Raydar.'
                      : 'Connect your first email or account to start '
                            'tracking your spending.',
                  textAlign: TextAlign.center,
                  style: context.textTheme.bodyMedium?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                    height: 1.5,
                  ),
                ),
              ),
              SizedBox(height: AppSpacing.xl.h),
              SizedBox(
                width: double.infinity,
                child: ElevatedButton(
                  onPressed: onAddSender,
                  style: ElevatedButton.styleFrom(
                    backgroundColor: context.colorScheme.primary,
                    foregroundColor: context.colorScheme.onPrimary,
                    padding: EdgeInsets.symmetric(vertical: AppSpacing.lg.h),
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(16),
                    ),
                    elevation: 0,
                    shadowColor: context.colorScheme.primary.withValues(
                      alpha: 0.1,
                    ),
                  ),
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      Icon(Icons.add_circle_outline, size: 20.r),
                      SizedBox(width: AppSpacing.sm.w),
                      Text(
                        'Add your first sender',
                        style: TextStyle(
                          fontSize: 15.sp,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
              if (supportsSiriShortcut) ...[
                AppSpacing.verticalLg,
                SizedBox(
                  width: double.infinity,
                  child: AppButton(
                    label: 'Log spend with Siri',
                    variant: AppButtonVariant.tonal,
                    icon: Icons.bolt_outlined,
                    onPressed: () => launchAppLink(AppConfig.logSpendShortcut),
                  ),
                ),
              ],
              SizedBox(height: AppSpacing.huge.h),
            ],
          ),
        ),
      ],
    );
  }
}

class _PulsingCircle extends StatefulWidget {
  const _PulsingCircle({required this.size, required this.color});

  final double size;
  final Color color;

  @override
  State<_PulsingCircle> createState() => _PulsingCircleState();
}

class _PulsingCircleState extends State<_PulsingCircle>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;
  late final Animation<double> _opacity;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 2000),
    )..repeat(reverse: true);
    _opacity = Tween<double>(
      begin: 0.4,
      end: 1.0,
    ).animate(CurvedAnimation(parent: _controller, curve: Curves.easeInOut));
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return FadeTransition(
      opacity: _opacity,
      child: Container(
        width: widget.size,
        height: widget.size,
        decoration: BoxDecoration(color: widget.color, shape: BoxShape.circle),
      ),
    );
  }
}
