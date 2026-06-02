import 'dart:math';
import 'dart:ui' as ui;

import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';

class RadarSweep extends StatefulWidget {
  const RadarSweep({required this.size, this.isActive = true, super.key});

  static const double defaultSize = 200;
  static const double centerSize = 56;
  static const double centerIconSize = 28;

  final double size;
  final bool isActive;

  @override
  State<RadarSweep> createState() => _RadarSweepState();
}

class _RadarSweepState extends State<RadarSweep> with TickerProviderStateMixin {
  late final AnimationController _sweepController;
  late final AnimationController _pulseController;

  @override
  void initState() {
    super.initState();
    _sweepController = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 4000),
    );
    _pulseController = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 3000),
    )..repeat(reverse: true);

    if (widget.isActive) {
      _sweepController.repeat();
    }
  }

  @override
  void didUpdateWidget(RadarSweep oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.isActive && !oldWidget.isActive) {
      _sweepController.repeat();
    } else if (!widget.isActive && oldWidget.isActive) {
      _sweepController.stop();
    }
  }

  @override
  void dispose() {
    _sweepController.dispose();
    _pulseController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return RepaintBoundary(
      child: SizedBox(
        width: widget.size,
        height: widget.size,
        child: Stack(
          alignment: Alignment.center,
          children: [
            AnimatedBuilder(
              animation: Listenable.merge([_sweepController, _pulseController]),
              builder: (context, _) {
                return CustomPaint(
                  size: Size(widget.size, widget.size),
                  painter: _RadarPainter(
                    sweepAngle: _sweepController.value * 2 * pi,
                    pulseProgress: _pulseController.value,
                  ),
                );
              },
            ),
            // Center icon
            Container(
              width: RadarSweep.centerSize.r,
              height: RadarSweep.centerSize.r,
              decoration: const BoxDecoration(
                color: AppColors.accentBlue,
                shape: BoxShape.circle,
              ),
              child: Icon(
                Icons.sync,
                size: RadarSweep.centerIconSize.r,
                color: Colors.white,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _RadarPainter extends CustomPainter {
  _RadarPainter({required this.sweepAngle, required this.pulseProgress});

  final double sweepAngle;
  final double pulseProgress;

  @override
  void paint(Canvas canvas, Size size) {
    final center = Offset(size.width / 2, size.height / 2);
    final maxRadius = size.width / 2;

    // Concentric rings
    final ringPaint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.5;

    // Inner ring (33%) — 5% opacity
    ringPaint.color = AppColors.accentBlue.withValues(alpha: 0.05);
    canvas.drawCircle(center, maxRadius * 0.33, ringPaint);

    // Middle ring (66%) — 10% opacity
    ringPaint.color = AppColors.accentBlue.withValues(alpha: 0.10);
    canvas.drawCircle(center, maxRadius * 0.66, ringPaint);

    // Outer ring (100%) — breathes between 10% and 20% opacity
    final outerAlpha = 0.10 + (0.10 * pulseProgress);
    ringPaint.color = AppColors.accentBlue.withValues(alpha: outerAlpha);
    canvas.drawCircle(center, maxRadius, ringPaint);

    // Sweep trail — 60-degree arc behind sweep line.
    // Uses a fixed 0→60° gradient rotated into position to avoid
    // wrap-around artefacts when the sweep crosses the 0° boundary.
    final trailPaint = Paint()..style = PaintingStyle.fill;
    final trailRect = Rect.fromCircle(center: center, radius: maxRadius);
    trailPaint.shader = SweepGradient(
      startAngle: 0,
      endAngle: pi / 3,
      colors: [
        AppColors.accentBlue.withValues(alpha: 0.0),
        AppColors.accentBlue.withValues(alpha: 0.12),
      ],
      transform: GradientRotation(sweepAngle - (pi / 3)),
    ).createShader(trailRect);
    canvas.drawArc(trailRect, sweepAngle - (pi / 3), pi / 3, true, trailPaint);

    // Sweep line
    final lineEnd = Offset(
      center.dx + maxRadius * cos(sweepAngle),
      center.dy + maxRadius * sin(sweepAngle),
    );
    final linePaint = Paint()
      ..shader = ui.Gradient.linear(center, lineEnd, [
        AppColors.accentBlue.withValues(alpha: 0.0),
        AppColors.accentBlue.withValues(alpha: 0.5),
      ])
      ..strokeWidth = 1.5
      ..style = PaintingStyle.stroke;
    canvas.drawLine(center, lineEnd, linePaint);
  }

  @override
  bool shouldRepaint(_RadarPainter oldDelegate) =>
      sweepAngle != oldDelegate.sweepAngle ||
      pulseProgress != oldDelegate.pulseProgress;
}
