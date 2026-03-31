import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class SwipeableCard extends StatefulWidget {
  const SwipeableCard({
    required this.itemKey,
    required this.child,
    required this.onSwipeRight,
    required this.onSwipeLeft,
    this.enabled = true,
    this.approveLabel = 'APPROVE',
    super.key,
  });

  final String itemKey;
  final Widget child;
  final VoidCallback onSwipeRight;
  final VoidCallback onSwipeLeft;
  final bool enabled;
  final String approveLabel;

  @override
  State<SwipeableCard> createState() => _SwipeableCardState();
}

class _SwipeableCardState extends State<SwipeableCard>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;
  double _dragX = 0;
  bool _isDragging = false;
  Animation<double>? _activeAnimation;

  static const _swipeThreshold = 0.35;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 250),
    );
    _controller.addListener(_onAnimationTick);
  }

  @override
  void dispose() {
    _controller.removeListener(_onAnimationTick);
    _controller.dispose();
    super.dispose();
  }

  void _onAnimationTick() {
    if (mounted && _activeAnimation != null) {
      setState(() {
        _dragX = _activeAnimation!.value;
      });
    }
  }

  double get _screenWidth => MediaQuery.sizeOf(context).width;
  double get _progress => (_dragX.abs() / _screenWidth).clamp(0.0, 1.0);

  void _onPanStart(DragStartDetails details) {
    if (!widget.enabled) return;
    _isDragging = true;
    _controller.stop();
  }

  void _onPanUpdate(DragUpdateDetails details) {
    if (!widget.enabled || !_isDragging) return;
    setState(() {
      _dragX += details.delta.dx;
    });
  }

  void _onPanEnd(DragEndDetails details) {
    if (!widget.enabled || !_isDragging) return;
    _isDragging = false;

    if (_dragX > _screenWidth * _swipeThreshold) {
      _animateOffScreen(toRight: true);
    } else if (_dragX < -_screenWidth * _swipeThreshold) {
      _animateOffScreen(toRight: false);
    } else {
      _springBack();
    }
  }

  void _animateOffScreen({required bool toRight}) {
    final target = toRight ? _screenWidth : -_screenWidth;

    _activeAnimation = Tween<double>(
      begin: _dragX,
      end: target,
    ).animate(CurvedAnimation(parent: _controller, curve: Curves.easeOut));

    _controller.forward(from: 0).then((_) {
      _activeAnimation = null;
      if (toRight) {
        widget.onSwipeRight();
      } else {
        widget.onSwipeLeft();
      }
      // Reset for the next card.
      if (mounted) {
        setState(() {
          _dragX = 0;
        });
        _controller.reset();
      }
    });
  }

  void _springBack() {
    _activeAnimation = Tween<double>(
      begin: _dragX,
      end: 0,
    ).animate(CurvedAnimation(parent: _controller, curve: Curves.easeOut));

    _controller.forward(from: 0);
  }

  @override
  Widget build(BuildContext context) {
    final isSwipingRight = _dragX > 0;
    final bgColor = isSwipingRight
        ? AppColors.confidenceHigh
        : AppColors.confidenceLow;
    final bgLabel = isSwipingRight ? widget.approveLabel : 'REJECT';
    final bgIcon = isSwipingRight ? Icons.check_circle : Icons.cancel;
    final bgAlignment = isSwipingRight
        ? Alignment.centerLeft
        : Alignment.centerRight;

    return Stack(
      children: [
        // Background revealed by drag
        if (_progress > 0)
          Positioned.fill(
            child: _SwipeBackground(
              alignment: bgAlignment,
              color: bgColor,
              label: bgLabel,
              icon: bgIcon,
            ),
          ),
        // Card
        Transform.translate(
          offset: Offset(_dragX, 0),
          child: GestureDetector(
            onHorizontalDragStart: _onPanStart,
            onHorizontalDragUpdate: _onPanUpdate,
            onHorizontalDragEnd: _onPanEnd,
            child: widget.child,
          ),
        ),
      ],
    );
  }
}

class _SwipeBackground extends StatelessWidget {
  const _SwipeBackground({
    required this.alignment,
    required this.color,
    required this.label,
    required this.icon,
  });

  final Alignment alignment;
  final Color color;
  final String label;
  final IconData icon;

  @override
  Widget build(BuildContext context) {
    return Container(
      alignment: alignment,
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.xxl.w),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.1),
        borderRadius: BorderRadius.circular(16.r),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, color: color, size: 32.r),
          SizedBox(height: AppSpacing.sm.h),
          Text(
            label,
            style: GoogleFonts.inter(
              fontSize: 10.sp,
              fontWeight: FontWeight.w600,
              color: color,
              letterSpacing: 2,
            ),
          ),
        ],
      ),
    );
  }
}
