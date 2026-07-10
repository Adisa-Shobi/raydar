import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

const _animationDuration = Duration(milliseconds: 800);
const _maxSegments = 5;
const _opacityLevels = [1.0, 0.8, 0.6, 0.45, 0.3];

class AllocationBar extends StatefulWidget {
  const AllocationBar({required this.categories, super.key});

  static const double barHeight = 48;
  static const double barRadius = 12;

  final List<CategoryBreakdown> categories;

  /// Caps categories at [_maxSegments], merging the rest into "Other".
  static List<CategoryBreakdown> consolidate(
    List<CategoryBreakdown> categories,
  ) {
    if (categories.length <= _maxSegments) return categories;

    final sorted = List<CategoryBreakdown>.from(categories)
      ..sort((a, b) => b.percentage.compareTo(a.percentage));

    final top = sorted.take(_maxSegments - 1).toList();
    final rest = sorted.skip(_maxSegments - 1);

    final otherAmount = rest.fold(Decimal.zero, (sum, c) => sum + c.amount);
    final otherPercentage = rest.fold(0.0, (sum, c) => sum + c.percentage);
    final currency = categories.first.currency;
    final currencySymbol = categories.first.currencySymbol;

    top.add(
      CategoryBreakdown(
        category: 'Other',
        amount: otherAmount,
        percentage: otherPercentage,
        currency: currency,
        currencySymbol: currencySymbol,
      ),
    );

    return top;
  }

  @override
  State<AllocationBar> createState() => _AllocationBarState();
}

class _AllocationBarState extends State<AllocationBar>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;
  late final Animation<double> _legendOpacity;
  List<CurvedAnimation> _segmentAnimations = [];
  bool _hasAnimated = false;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: _animationDuration,
    );
    _legendOpacity = CurvedAnimation(
      parent: _controller,
      curve: const Interval(0.7, 1.0, curve: Curves.easeIn),
    );
  }

  void _buildSegmentAnimations(int count) {
    for (final anim in _segmentAnimations) {
      anim.dispose();
    }
    _segmentAnimations = List.generate(count, (i) {
      final intervalStart = (i * 0.15).clamp(0.0, 0.6);
      final intervalEnd = (intervalStart + 0.4).clamp(0.0, 1.0);
      return CurvedAnimation(
        parent: _controller,
        curve: Interval(intervalStart, intervalEnd, curve: Curves.easeOutCubic),
      );
    });
  }

  @override
  void dispose() {
    for (final anim in _segmentAnimations) {
      anim.dispose();
    }
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final consolidated = widget.categories.isEmpty
        ? <CategoryBreakdown>[]
        : AllocationBar.consolidate(widget.categories);

    if (consolidated.length != _segmentAnimations.length) {
      _buildSegmentAnimations(consolidated.length);
      if (_hasAnimated) {
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (mounted) {
            _controller.reset();
            _controller.forward();
          }
        });
      }
    }

    if (!_hasAnimated && consolidated.isNotEmpty) {
      _hasAnimated = true;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) _controller.forward();
      });
    }

    return Padding(
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const SectionLabel('Allocation'),
          SizedBox(height: AppSpacing.lg.h),
          if (consolidated.isEmpty)
            _buildEmptyBar(context)
          else
            _buildAnimatedBar(context, consolidated),
          SizedBox(height: AppSpacing.md.h),
          FadeTransition(
            opacity: _legendOpacity,
            child: _buildLegend(context, consolidated),
          ),
        ],
      ),
    );
  }

  Widget _buildEmptyBar(BuildContext context) {
    return Container(
      height: AllocationBar.barHeight.h,
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(AllocationBar.barRadius),
      ),
      alignment: Alignment.center,
      child: Text(
        'No data yet',
        style: context.textTheme.bodySmall?.copyWith(
          color: context.colorScheme.onSurfaceVariant,
        ),
      ),
    );
  }

  Widget _buildAnimatedBar(
    BuildContext context,
    List<CategoryBreakdown> consolidated,
  ) {
    final sorted = List<CategoryBreakdown>.from(consolidated)
      ..sort((a, b) => b.percentage.compareTo(a.percentage));

    return AnimatedBuilder(
      animation: _controller,
      builder: (context, _) {
        return ClipRRect(
          borderRadius: BorderRadius.circular(AllocationBar.barRadius),
          child: SizedBox(
            height: AllocationBar.barHeight.h,
            child: Row(
              children: List.generate(sorted.length, (i) {
                final segmentAnim = _segmentAnimations[i];
                final opacity = i < _opacityLevels.length
                    ? _opacityLevels[i]
                    : 0.25;
                final targetFlex = (sorted[i].percentage * 100).round().clamp(
                  1,
                  10000,
                );
                final currentFlex = (segmentAnim.value * targetFlex)
                    .round()
                    .clamp(0, targetFlex);

                if (currentFlex == 0) return const SizedBox.shrink();

                return Expanded(
                  flex: currentFlex,
                  child: Container(
                    decoration: BoxDecoration(
                      color: context.colorScheme.primary.withValues(
                        alpha: opacity,
                      ),
                      border: i > 0
                          ? Border(
                              left: BorderSide(
                                color: Colors.white.withValues(alpha: 0.1),
                                width: 1,
                              ),
                            )
                          : null,
                    ),
                    alignment: Alignment.center,
                    child: segmentAnim.value > 0.6
                        ? Text(
                            '${sorted[i].percentage.round()}%',
                            style: TextStyle(
                              fontSize: 10.sp,
                              fontWeight: FontWeight.w700,
                              color: opacity > 0.5
                                  ? Colors.white
                                  : context.colorScheme.primary.withValues(
                                      alpha: 0.7,
                                    ),
                            ),
                            overflow: TextOverflow.ellipsis,
                          )
                        : null,
                  ),
                );
              }),
            ),
          ),
        );
      },
    );
  }

  Widget _buildLegend(
    BuildContext context,
    List<CategoryBreakdown> consolidated,
  ) {
    final sorted = List<CategoryBreakdown>.from(consolidated)
      ..sort((a, b) => b.percentage.compareTo(a.percentage));

    return Wrap(
      spacing: AppSpacing.lg.w,
      runSpacing: AppSpacing.sm.h,
      children: List.generate(sorted.length, (i) {
        final opacity = i < _opacityLevels.length ? _opacityLevels[i] : 0.25;
        return Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 8,
              height: 8,
              decoration: BoxDecoration(
                color: context.colorScheme.primary.withValues(alpha: opacity),
                shape: BoxShape.circle,
              ),
            ),
            SizedBox(width: 6.w),
            Text(
              '${sorted[i].category} (${sorted[i].percentage.round()}%)',
              style: context.textTheme.bodySmall?.copyWith(
                fontWeight: FontWeight.w500,
                color: context.colorScheme.primary,
              ),
            ),
          ],
        );
      }),
    );
  }
}
