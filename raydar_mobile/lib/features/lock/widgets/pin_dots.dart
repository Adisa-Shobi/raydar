import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/features/lock/lock_constants.dart';

/// PIN entry indicator — outlined rounded-square boxes, one per digit, with a
/// centered dot when filled. The box at the next entry position gets the accent
/// border. Box size is derived from the available width so every digit fits.
class PinDots extends StatefulWidget {
  const PinDots({
    required this.length,
    required this.value,
    this.error = false,
    this.success = false,
    this.loading = false,
    this.reduceMotion = false,
    super.key,
  });

  /// Preferred box size; shrinks to fit when the row would otherwise overflow.
  static const double _maxBoxSize = 46;
  static const double _gap = 10; // total horizontal padding per box

  final int length;
  final String value;
  final bool error;
  final bool success;

  /// Verifying / authenticating — pulses the boxes so the user sees work
  /// happening during the (sub-second) PIN check.
  final bool loading;

  /// Honour the platform "reduce motion" setting: skip the shake + pulse.
  final bool reduceMotion;

  @override
  State<PinDots> createState() => _PinDotsState();
}

class _PinDotsState extends State<PinDots> with TickerProviderStateMixin {
  late final AnimationController _shakeController;
  late final Animation<double> _shake;
  late final AnimationController _pulseController;

  @override
  void initState() {
    super.initState();
    _shakeController = AnimationController(
      vsync: this,
      duration: LockConstants.shake,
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
    _pulseController = AnimationController(
      vsync: this,
      duration: LockConstants.pulse,
      lowerBound: 0.4,
      upperBound: 1.0,
      value: 1.0,
    );
    _syncPulse();
  }

  @override
  void didUpdateWidget(covariant PinDots oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.error && !oldWidget.error && !widget.reduceMotion) {
      _shakeController.forward(from: 0);
    }
    if (widget.loading != oldWidget.loading ||
        widget.reduceMotion != oldWidget.reduceMotion) {
      _syncPulse();
    }
  }

  void _syncPulse() {
    if (widget.loading && !widget.reduceMotion) {
      _pulseController.repeat(reverse: true);
    } else {
      _pulseController
        ..stop()
        ..value = 1.0;
    }
  }

  @override
  void dispose() {
    _shakeController.dispose();
    _pulseController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final maxBox = PinDots._maxBoxSize.r;
        final gap = PinDots._gap.w;
        final fit = constraints.maxWidth.isFinite
            ? (constraints.maxWidth / widget.length) - gap
            : maxBox;
        final boxSize = math.max(0.0, math.min(maxBox, fit));
        final dotSize = boxSize * 0.28;

        return AnimatedBuilder(
          animation: Listenable.merge([_shake, _pulseController]),
          builder: (context, _) {
            return Transform.translate(
              offset: Offset(_shake.value, 0),
              child: Opacity(
                opacity: widget.loading ? _pulseController.value : 1.0,
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: List.generate(widget.length, (i) {
                    return Padding(
                      padding: EdgeInsets.symmetric(horizontal: gap / 2),
                      child: _box(context, i, boxSize, dotSize),
                    );
                  }),
                ),
              ),
            );
          },
        );
      },
    );
  }

  Widget _box(BuildContext context, int i, double boxSize, double dotSize) {
    final filled = i < widget.value.length;
    final active =
        i == widget.value.length &&
        !widget.error &&
        !widget.success &&
        !widget.loading;
    return AnimatedContainer(
      duration: const Duration(milliseconds: 160),
      curve: Curves.easeOut,
      width: boxSize,
      height: boxSize,
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: _borderColor(context, active), width: 1.5),
      ),
      alignment: Alignment.center,
      child: filled
          ? AnimatedContainer(
              duration: const Duration(milliseconds: 160),
              curve: Curves.easeOut,
              width: dotSize,
              height: dotSize,
              decoration: BoxDecoration(
                color: _dotColor(context),
                shape: BoxShape.circle,
              ),
            )
          : const SizedBox.shrink(),
    );
  }

  Color _borderColor(BuildContext context, bool active) {
    if (widget.success) return context.colorScheme.tertiary;
    if (widget.error) return context.colorScheme.error;
    if (active) return AppColors.accentBlue;
    return context.colorScheme.primary.withValues(alpha: 0.1);
  }

  Color _dotColor(BuildContext context) {
    if (widget.success) return context.colorScheme.tertiary;
    if (widget.error) return context.colorScheme.error;
    return context.colorScheme.primary;
  }
}
