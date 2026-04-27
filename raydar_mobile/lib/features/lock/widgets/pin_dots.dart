import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';

class PinDots extends StatefulWidget {
  const PinDots({
    required this.length,
    required this.value,
    this.error = false,
    this.success = false,
    super.key,
  });

  final int length;
  final String value;
  final bool error;
  final bool success;

  @override
  State<PinDots> createState() => _PinDotsState();
}

class _PinDotsState extends State<PinDots> with SingleTickerProviderStateMixin {
  late final AnimationController _shakeController;
  late final Animation<double> _shake;

  @override
  void initState() {
    super.initState();
    _shakeController = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 360),
    );
    _shake =
        TweenSequence<double>([
          TweenSequenceItem(tween: Tween(begin: 0, end: -8), weight: 1),
          TweenSequenceItem(tween: Tween(begin: -8, end: 8), weight: 1),
          TweenSequenceItem(tween: Tween(begin: 8, end: -5), weight: 1),
          TweenSequenceItem(tween: Tween(begin: -5, end: 5), weight: 1),
          TweenSequenceItem(tween: Tween(begin: 5, end: 0), weight: 1),
        ]).animate(
          CurvedAnimation(parent: _shakeController, curve: Curves.easeInOut),
        );
  }

  @override
  void didUpdateWidget(covariant PinDots oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.error && !oldWidget.error) {
      _shakeController.forward(from: 0);
    }
  }

  @override
  void dispose() {
    _shakeController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AnimatedBuilder(
      animation: _shake,
      builder: (context, child) {
        return Transform.translate(
          offset: Offset(_shake.value, 0),
          child: child,
        );
      },
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: List.generate(widget.length, (i) {
          final filled = i < widget.value.length;
          final color = _resolveColor(context, filled);
          final borderColor = _resolveBorderColor(context);
          return Padding(
            padding: EdgeInsets.symmetric(horizontal: 9.w),
            child: AnimatedContainer(
              duration: const Duration(milliseconds: 160),
              curve: Curves.easeOut,
              width: 14.r,
              height: 14.r,
              decoration: BoxDecoration(
                color: color,
                shape: BoxShape.circle,
                border: Border.all(color: borderColor, width: 1.5),
              ),
              transform: Matrix4.identity()
                ..scaleByDouble(
                  filled && !widget.error && !widget.success ? 1.05 : 1.0,
                  filled && !widget.error && !widget.success ? 1.05 : 1.0,
                  1,
                  1,
                ),
              transformAlignment: Alignment.center,
            ),
          );
        }),
      ),
    );
  }

  Color _resolveColor(BuildContext context, bool filled) {
    if (widget.success) return _positive(context);
    if (widget.error) return context.colorScheme.error;
    return filled ? context.colorScheme.primary : Colors.transparent;
  }

  Color _resolveBorderColor(BuildContext context) {
    if (widget.success) return _positive(context);
    if (widget.error) return context.colorScheme.error;
    return context.colorScheme.primary.withValues(alpha: 0.2);
  }

  Color _positive(BuildContext context) => context.colorScheme.tertiary;
}
