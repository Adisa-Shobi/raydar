import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/currency_formatter.dart';
import 'package:raydar_mobile/features/welcome/welcome_sample_data.dart';
import 'package:raydar_mobile/features/welcome/widgets/sample_spending_card.dart';

/// Screen 3: the payoff. One flat, chronological list of labeled payments —
/// never grouped into category buckets. Rows drop in with a short stagger.
class PreviewDashboard extends StatelessWidget {
  const PreviewDashboard({super.key});

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          AppSpacing.verticalXl,
          Text(
            'See where your money goes',
            style: context.textTheme.headlineSmall?.copyWith(
              color: context.colorScheme.primary,
            ),
          ),
          AppSpacing.verticalSm,
          Text(
            'Raydar finds payments in your email and labels each one. '
            'Here is a sample.',
            style: context.textTheme.bodyMedium?.copyWith(
              color: context.colorScheme.onSurfaceVariant,
            ),
          ),
          AppSpacing.verticalXxl,
          SampleSpendingCard(
            subtitle: Text(
              '${sampleTransactions.length} payments found this month',
              style: context.textTheme.bodySmall?.copyWith(
                color: context.colorScheme.onSurfaceVariant,
              ),
            ),
            rows: [
              for (final (i, t) in sampleTransactions.indexed)
                _DropIn(
                  index: i,
                  child: _PreviewRow(transaction: t),
                ),
            ],
          ),
          AppSpacing.verticalXl,
        ],
      ),
    );
  }
}

/// Richer than page 1's row: directional icon + category pill.
class _PreviewRow extends StatelessWidget {
  const _PreviewRow({required this.transaction});

  final Transaction transaction;

  bool get _isCredit => transaction.transactionType == 'credit';

  @override
  Widget build(BuildContext context) {
    final amount = formatCurrency(
      transaction.amount,
      symbol: transaction.currencySymbol,
      decimalDigits: 2,
    );

    return Padding(
      padding: EdgeInsets.symmetric(vertical: AppSpacing.md.h),
      child: Row(
        children: [
          Container(
            width: 36.r,
            height: 36.r,
            decoration: BoxDecoration(
              color: context.colorScheme.surfaceContainerLow,
              shape: BoxShape.circle,
            ),
            child: Icon(
              iconForCategory(transaction.category),
              size: 18.r,
              color: context.colorScheme.onSurfaceVariant,
            ),
          ),
          AppSpacing.horizontalMd,
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  transaction.merchantName ?? Transaction.unknownMerchant,
                  style: context.textTheme.bodyLarge?.copyWith(
                    fontWeight: FontWeight.w500,
                    color: context.colorScheme.primary,
                  ),
                ),
                SizedBox(height: 4.h),
                Container(
                  padding: EdgeInsets.symmetric(
                    horizontal: AppSpacing.sm.w,
                    vertical: 2.h,
                  ),
                  decoration: BoxDecoration(
                    color: context.colorScheme.surfaceContainerHigh,
                    borderRadius: BorderRadius.circular(AppSpacing.lg.r),
                  ),
                  child: Text(
                    transaction.category,
                    style: context.textTheme.labelSmall?.copyWith(
                      color: context.colorScheme.onSurfaceVariant,
                    ),
                  ),
                ),
              ],
            ),
          ),
          AppSpacing.horizontalMd,
          Text(
            _isCredit ? '+$amount' : amount,
            style: context.textTheme.bodyLarge?.copyWith(
              fontWeight: FontWeight.w600,
              color: _isCredit
                  ? AppColors.confidenceHigh
                  : context.colorScheme.primary,
            ),
          ),
        ],
      ),
    );
  }
}

/// Staggered fade/slide drop-in (460ms, delay 120 + i*90ms).
class _DropIn extends StatefulWidget {
  const _DropIn({required this.index, required this.child});

  final int index;
  final Widget child;

  @override
  State<_DropIn> createState() => _DropInState();
}

class _DropInState extends State<_DropIn> with SingleTickerProviderStateMixin {
  late final _controller = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 460),
  );
  late final _curve = CurvedAnimation(
    parent: _controller,
    curve: Curves.easeOutCubic,
  );
  late final _slide = Tween<Offset>(
    begin: const Offset(0, 0.08),
    end: Offset.zero,
  ).animate(_curve);
  Timer? _delayTimer;

  @override
  void initState() {
    super.initState();
    _delayTimer = Timer(Duration(milliseconds: 120 + widget.index * 90), () {
      if (mounted) _controller.forward();
    });
  }

  @override
  void dispose() {
    _delayTimer?.cancel();
    _curve.dispose();
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return FadeTransition(
      opacity: _curve,
      child: SlideTransition(position: _slide, child: widget.child),
    );
  }
}
