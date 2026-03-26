import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class SwipeableCard extends StatefulWidget {
  const SwipeableCard({
    required this.child,
    required this.onSwipeRight,
    required this.onSwipeLeft,
    this.enabled = true,
    super.key,
  });

  final Widget child;
  final VoidCallback onSwipeRight;
  final VoidCallback onSwipeLeft;
  final bool enabled;

  @override
  State<SwipeableCard> createState() => _SwipeableCardState();
}

class _SwipeableCardState extends State<SwipeableCard>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;
  Offset _dragOffset = Offset.zero;
  bool _isDragging = false;

  static const _swipeThresholdFraction = 0.4;
  static const _rotationFactor = 0.0008;
  static const _maxOverlayOpacity = 0.4;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 300),
    );
    _controller.addListener(_onAnimationTick);
  }

  @override
  void dispose() {
    _controller.removeListener(_onAnimationTick);
    _controller.dispose();
    super.dispose();
  }

  Animation<Offset>? _activeAnimation;

  void _onAnimationTick() {
    if (mounted && _activeAnimation != null) {
      setState(() {
        _dragOffset = _activeAnimation!.value;
      });
    }
  }

  double get _screenWidth => MediaQuery.sizeOf(context).width;
  double get _threshold => _screenWidth * _swipeThresholdFraction;

  void _onPanStart(DragStartDetails details) {
    if (!widget.enabled) return;
    _isDragging = true;
    _controller.stop();
  }

  void _onPanUpdate(DragUpdateDetails details) {
    if (!widget.enabled || !_isDragging) return;
    setState(() {
      _dragOffset += details.delta;
    });
  }

  void _onPanEnd(DragEndDetails details) {
    if (!widget.enabled || !_isDragging) return;
    _isDragging = false;

    if (_dragOffset.dx > _threshold) {
      _animateOffScreen(toRight: true);
    } else if (_dragOffset.dx < -_threshold) {
      _animateOffScreen(toRight: false);
    } else {
      _springBack();
    }
  }

  void _animateOffScreen({required bool toRight}) {
    final target = Offset(
      toRight ? _screenWidth * 1.5 : -_screenWidth * 1.5,
      _dragOffset.dy,
    );

    _activeAnimation = Tween<Offset>(
      begin: _dragOffset,
      end: target,
    ).animate(CurvedAnimation(parent: _controller, curve: Curves.easeOut));

    _controller.forward(from: 0).then((_) {
      _activeAnimation = null;
      if (toRight) {
        widget.onSwipeRight();
      } else {
        widget.onSwipeLeft();
      }
      setState(() {
        _dragOffset = Offset.zero;
      });
      _controller.reset();
    });
  }

  void _springBack() {
    _activeAnimation = Tween<Offset>(
      begin: _dragOffset,
      end: Offset.zero,
    ).animate(CurvedAnimation(parent: _controller, curve: Curves.elasticOut));

    _controller.forward(from: 0);
  }

  double get _overlayProgress =>
      (_dragOffset.dx.abs() / _threshold).clamp(0.0, 1.0);

  @override
  Widget build(BuildContext context) {
    final rotation = _dragOffset.dx * _rotationFactor;
    final isSwipingRight = _dragOffset.dx > 0;
    final overlayColor = isSwipingRight
        ? AppColors.confidenceHigh
        : AppColors.confidenceLow;

    return GestureDetector(
      onPanStart: _onPanStart,
      onPanUpdate: _onPanUpdate,
      onPanEnd: _onPanEnd,
      child: Transform.translate(
        offset: _dragOffset,
        child: Transform.rotate(
          angle: rotation,
          child: Stack(
            children: [
              widget.child,
              if (_overlayProgress > 0)
                Positioned.fill(
                  child: IgnorePointer(
                    child: Container(
                      decoration: BoxDecoration(
                        color: overlayColor.withValues(
                          alpha: _overlayProgress * _maxOverlayOpacity,
                        ),
                        borderRadius: BorderRadius.circular(16.r),
                      ),
                    ),
                  ),
                ),
              if (_overlayProgress > 0.2)
                Positioned.fill(
                  child: IgnorePointer(
                    child: Center(
                      child: Transform.rotate(
                        angle: -rotation,
                        child: Opacity(
                          opacity: ((_overlayProgress - 0.2) / 0.8).clamp(
                            0.0,
                            1.0,
                          ),
                          child: Container(
                            padding: EdgeInsets.symmetric(
                              horizontal: AppSpacing.xl.w,
                              vertical: AppSpacing.md.h,
                            ),
                            decoration: BoxDecoration(
                              border: Border.all(color: Colors.white, width: 3),
                              borderRadius: BorderRadius.circular(12.r),
                            ),
                            child: Text(
                              isSwipingRight ? 'APPROVE' : 'REJECT',
                              style: context.textTheme.headlineSmall?.copyWith(
                                color: Colors.white,
                                fontWeight: FontWeight.w800,
                                letterSpacing: 2,
                              ),
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}
