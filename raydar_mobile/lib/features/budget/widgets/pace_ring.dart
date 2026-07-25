import 'dart:math';

import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';

/// Circular pace gauge: a full-circle track with a colored arc showing how
/// far into the month's expected spend the user has actually spent, plus a
/// fixed marker for "typical pace". [fillFraction] is 0..1 of the ring;
/// pass 0 (or [showFill]: false) for the building-baseline state, which
/// renders as a bare, unmarked track.
class PaceRing extends StatelessWidget {
  const PaceRing({
    required this.fillFraction,
    required this.color,
    required this.child,
    this.showFill = true,
    this.showMarker = true,
    this.size = 220,
    super.key,
  });

  final double fillFraction;
  final Color color;
  final Widget child;
  final bool showFill;
  final bool showMarker;
  final double size;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: size.r,
      height: size.r,
      child: CustomPaint(
        painter: _PaceRingPainter(
          fillFraction: showFill ? fillFraction.clamp(0, 1) : 0,
          showMarker: showMarker,
          trackColor: context.colorScheme.surfaceContainerHigh,
          fillColor: color,
          markerFillColor: context.colorScheme.surface,
          markerBorderColor: context.colorScheme.onSurfaceVariant.withValues(
            alpha: 0.4,
          ),
        ),
        child: Center(child: child),
      ),
    );
  }
}

class _PaceRingPainter extends CustomPainter {
  _PaceRingPainter({
    required this.fillFraction,
    required this.showMarker,
    required this.trackColor,
    required this.fillColor,
    required this.markerFillColor,
    required this.markerBorderColor,
  });

  final double fillFraction;
  final bool showMarker;
  final Color trackColor;
  final Color fillColor;
  final Color markerFillColor;
  final Color markerBorderColor;

  // Ring represents pace ratio 0..1.5 across the full circle, so "typical
  // pace" (ratio == 1.0) sits at a fixed 2/3 of the way around — the fill
  // itself is what moves as actual spend changes.
  static const double _capRatio = 1.5;
  static const double _markerFraction = 1 / _capRatio;
  static const double _startAngle = -pi / 2; // 12 o'clock

  @override
  void paint(Canvas canvas, Size size) {
    final center = size.center(Offset.zero);
    final strokeWidth = size.width * 0.07;
    final radius = (size.width - strokeWidth) / 2;

    final trackPaint = Paint()
      ..color = trackColor
      ..style = PaintingStyle.stroke
      ..strokeWidth = strokeWidth;
    canvas.drawCircle(center, radius, trackPaint);

    if (fillFraction > 0) {
      final fillPaint = Paint()
        ..color = fillColor
        ..style = PaintingStyle.stroke
        ..strokeWidth = strokeWidth
        ..strokeCap = StrokeCap.round;
      canvas.drawArc(
        Rect.fromCircle(center: center, radius: radius),
        _startAngle,
        2 * pi * fillFraction,
        false,
        fillPaint,
      );
    }

    if (showMarker) {
      final angle = _startAngle + 2 * pi * _markerFraction;
      final markerCenter = center + Offset(cos(angle), sin(angle)) * radius;
      canvas.drawCircle(
        markerCenter,
        strokeWidth * 0.4,
        Paint()..color = markerFillColor,
      );
      canvas.drawCircle(
        markerCenter,
        strokeWidth * 0.4,
        Paint()
          ..color = markerBorderColor
          ..style = PaintingStyle.stroke
          ..strokeWidth = 2,
      );
    }
  }

  @override
  bool shouldRepaint(_PaceRingPainter oldDelegate) =>
      fillFraction != oldDelegate.fillFraction ||
      showMarker != oldDelegate.showMarker ||
      fillColor != oldDelegate.fillColor ||
      trackColor != oldDelegate.trackColor;
}
