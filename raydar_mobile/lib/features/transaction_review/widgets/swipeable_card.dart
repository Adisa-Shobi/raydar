import 'dart:math';

import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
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
    with TickerProviderStateMixin {
  late final AnimationController _controller;
  late final AnimationController _hintController;
  Animation<double>? _hintAnimation;
  double _dragX = 0;
  double _hintDx = 0;
  bool _isDragging = false;
  int _hintGeneration = 0;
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

    _hintController = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 1400),
    );
    _hintController.addListener(_onHintTick);

    _scheduleHint();
  }

  @override
  void didUpdateWidget(SwipeableCard oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.itemKey != widget.itemKey) {
      _hintGeneration++;
      _hintController.stop();
      _hintController.reset();
      setState(() {
        _dragX = 0;
        _hintDx = 0;
        _hintAnimation = null;
      });
      _scheduleHint();
    }
  }

  @override
  void dispose() {
    _hintController.removeListener(_onHintTick);
    _hintController.dispose();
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

  void _onHintTick() {
    if (mounted && _hintAnimation != null) {
      setState(() => _hintDx = _hintAnimation!.value);
    }
  }

  void _scheduleHint() async {
    final gen = ++_hintGeneration;
    await Future.delayed(const Duration(milliseconds: 600));
    if (!mounted || _isDragging || gen != _hintGeneration) return;

    final primaryDx = AppSpacing.xxxl.w;
    final secondaryDx = AppSpacing.xl.w;
    final goRightFirst = Random().nextBool();
    final first = goRightFirst ? primaryDx : -primaryDx;
    final second = goRightFirst ? -secondaryDx : secondaryDx;

    _hintAnimation = TweenSequence<double>([
      TweenSequenceItem(
        tween: Tween(
          begin: 0.0,
          end: first,
        ).chain(CurveTween(curve: Curves.easeOut)),
        weight: 35,
      ),
      TweenSequenceItem(
        tween: Tween(
          begin: first,
          end: 0.0,
        ).chain(CurveTween(curve: Curves.easeIn)),
        weight: 35,
      ),
      TweenSequenceItem(
        tween: Tween(
          begin: 0.0,
          end: second,
        ).chain(CurveTween(curve: Curves.easeOut)),
        weight: 15,
      ),
      TweenSequenceItem(
        tween: Tween(
          begin: second,
          end: 0.0,
        ).chain(CurveTween(curve: Curves.easeIn)),
        weight: 15,
      ),
    ]).animate(_hintController);

    _hintController.reset();
    await _hintController.forward();

    if (mounted) {
      setState(() {
        _hintDx = 0;
        _hintAnimation = null;
      });
    }
  }

  double get _screenWidth => MediaQuery.sizeOf(context).width;
  double get _totalDx => _dragX + _hintDx;
  double get _progress => (_totalDx.abs() / _screenWidth).clamp(0.0, 1.0);

  void _onPanStart(DragStartDetails details) {
    if (!widget.enabled) return;
    _isDragging = true;
    _hintGeneration++;
    _hintController.stop();
    _hintController.reset();
    setState(() => _hintDx = 0);
    _hintAnimation = null;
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
    final isSwipingRight = _totalDx > 0;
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
          offset: Offset(_dragX + _hintDx, 0),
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
            style: context.textTheme.labelSmall?.copyWith(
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
