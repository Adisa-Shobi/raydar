import 'package:decimal/decimal.dart';
import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:intl/intl.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// Cumulative actual-vs-typical spend trend: a solid line through today
/// against a dashed "typical month" line, with a marker at today. Replaces
/// the old pace ring, which implied a false 100%-of-limit ceiling — pace is
/// a comparison against a moving typical curve, not a portion of a whole.
class PaceTrend extends StatelessWidget {
  const PaceTrend({
    required this.series,
    required this.now,
    required this.color,
    this.height = 140,
    super.key,
  });

  final List<BudgetSeriesPoint> series;
  final DateTime now;
  final Color color;
  final double height;

  @override
  Widget build(BuildContext context) {
    final month = DateFormat.MMM().format(now);
    final muted = context.colorScheme.onSurfaceVariant;
    // Lines are structural, so they take the outline greys rather than the
    // (bluer, darker) muted text token: the dashed typical line reads as
    // outline, the fainter axis + drop-line as outlineVariant.
    final line = context.colorScheme.outline;
    final labelStyle = context.textTheme.labelSmall?.copyWith(color: muted);

    // Position "Today" under the dot using the painter's day→x mapping, so
    // there's a single today reference instead of a center label that drifts
    // away from the marker.
    final firstDay = series.isEmpty ? 1 : series.first.day;
    final lastDay = series.isEmpty ? now.day : series.last.day;
    final span = (lastDay - firstDay) <= 0 ? 1 : lastDay - firstDay;
    // The dot sits on the last point with real spend, not now.day — using
    // now.day here would let the label drift off the marker whenever the
    // series lags a day behind the device clock.
    var dotDay = now.day;
    for (final point in series) {
      if (point.actual != null) dotDay = point.day;
    }
    final todayFrac = (dotDay.clamp(firstDay, lastDay) - firstDay) / span;
    final labelHeight = (context.textTheme.labelSmall?.fontSize ?? 12) * 1.6;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SizedBox(
          height: height.h,
          child: CustomPaint(
            painter: _PaceTrendPainter(
              series: series,
              actualColor: color,
              expectedColor: line,
              dotRingColor: context.colorScheme.surface,
              axisColor: context.colorScheme.outlineVariant,
            ),
          ),
        ),
        AppSpacing.verticalSm,
        SizedBox(
          height: labelHeight,
          child: Stack(
            children: [
              // Hide an edge label once "Today" would sit close enough to
              // overlap it (within 15% of the axis width on either side).
              if (todayFrac > 0.15)
                Align(
                  alignment: Alignment.centerLeft,
                  child: Text('$month $firstDay', style: labelStyle),
                ),
              if (todayFrac < 0.85)
                Align(
                  alignment: Alignment.centerRight,
                  child: Text('$month $lastDay', style: labelStyle),
                ),
              Align(
                alignment: Alignment(2 * todayFrac - 1, 0),
                child: Text('Today', style: labelStyle),
              ),
            ],
          ),
        ),
        AppSpacing.verticalSm,
        Row(
          children: [
            _LegendSwatch(color: color, dashed: false),
            AppSpacing.horizontalXs,
            Text('You', style: labelStyle),
            AppSpacing.horizontalLg,
            _LegendSwatch(color: line, dashed: true),
            AppSpacing.horizontalXs,
            Text('Your typical month', style: labelStyle),
          ],
        ),
      ],
    );
  }
}

class _LegendSwatch extends StatelessWidget {
  const _LegendSwatch({required this.color, required this.dashed});

  final Color color;
  final bool dashed;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 14.w,
      height: 2.h,
      child: CustomPaint(
        painter: _SwatchPainter(color: color, dashed: dashed),
      ),
    );
  }
}

class _SwatchPainter extends CustomPainter {
  _SwatchPainter({required this.color, required this.dashed});

  final Color color;
  final bool dashed;

  @override
  void paint(Canvas canvas, Size size) {
    final paint = Paint()
      ..color = color
      ..strokeWidth = size.height;
    final y = size.height / 2;
    if (!dashed) {
      canvas.drawLine(Offset(0, y), Offset(size.width, y), paint);
      return;
    }
    _drawDashedLine(canvas, Offset(0, y), Offset(size.width, y), paint);
  }

  @override
  bool shouldRepaint(_SwatchPainter oldDelegate) =>
      color != oldDelegate.color || dashed != oldDelegate.dashed;
}

/// Draws the two cumulative curves, the today marker + drop-line, and the
/// baseline axis rule. No gridlines/ticks/interactivity — the design is
/// editorial-minimal, so CustomPaint is simpler than pulling in a chart
/// dependency.
/// ponytail: CustomPainter dual-line; swap to fl_chart only if touch
/// tooltips or axis ticks are needed later.
class _PaceTrendPainter extends CustomPainter {
  _PaceTrendPainter({
    required this.series,
    required this.actualColor,
    required this.expectedColor,
    required this.dotRingColor,
    required this.axisColor,
  });

  final List<BudgetSeriesPoint> series;
  final Color actualColor;
  final Color expectedColor;
  final Color dotRingColor;
  final Color axisColor;

  static const double _dotRadius = 4;
  // Lifts the building-state flat line off the axis rule so the divider
  // underneath it stays visible instead of being drawn over.
  static const double _baselineLift = 6;

  @override
  void paint(Canvas canvas, Size size) {
    if (series.length < 2) return;

    final maxValue = series.fold<Decimal>(Decimal.zero, (max, p) {
      final candidate = [p.actual, p.expected]
          .whereType<Decimal>()
          .fold<Decimal>(Decimal.zero, (a, b) => a > b ? a : b);
      return candidate > max ? candidate : max;
    });
    if (maxValue == Decimal.zero) return;

    final chartTop = _dotRadius + 2;
    final chartHeight = size.height - chartTop;
    final maxDouble = maxValue.toDouble();
    final firstDay = series.first.day;
    final lastDay = series.last.day;
    final span = (lastDay - firstDay).clamp(1, 1 << 30);

    double xFor(int day) => size.width * (day - firstDay) / span;
    double yFor(Decimal value) =>
        chartTop + chartHeight - (chartHeight * value.toDouble() / maxDouble);

    canvas.drawLine(
      Offset(0, size.height),
      Offset(size.width, size.height),
      Paint()
        ..color = axisColor
        ..strokeWidth = 1,
    );

    final expectedPoints = [
      for (final p in series)
        if (p.expected != null) Offset(xFor(p.day), yFor(p.expected!)),
    ];
    if (expectedPoints.isEmpty) {
      // Building baseline: no typical curve yet — draw it flat, lifted just
      // above the axis so the divider stays visible, so the legend's "Your
      // typical month" has a referent and "You" isn't a lonely line.
      final flatY = size.height - _baselineLift;
      _drawDashedLine(
        canvas,
        Offset(0, flatY),
        Offset(size.width, flatY),
        Paint()
          ..color = expectedColor
          ..strokeWidth = 2
          ..strokeCap = StrokeCap.round,
      );
    } else {
      _drawDashedPolyline(canvas, expectedPoints, expectedColor);
    }

    final actualPoints = [
      for (final p in series)
        if (p.actual != null) Offset(xFor(p.day), yFor(p.actual!)),
    ];
    if (actualPoints.length > 1) {
      final path = Path()..moveTo(actualPoints.first.dx, actualPoints.first.dy);
      for (final point in actualPoints.skip(1)) {
        path.lineTo(point.dx, point.dy);
      }
      canvas.drawPath(
        path,
        Paint()
          ..color = actualColor
          ..style = PaintingStyle.stroke
          ..strokeWidth = 2.5
          ..strokeCap = StrokeCap.round
          ..strokeJoin = StrokeJoin.round,
      );
    }

    if (actualPoints.isNotEmpty) {
      final dot = actualPoints.last;
      _drawDashedLine(
        canvas,
        Offset(dot.dx, dot.dy + _dotRadius),
        Offset(dot.dx, size.height),
        Paint()..color = axisColor,
      );
      canvas.drawCircle(dot, _dotRadius, Paint()..color = actualColor);
      canvas.drawCircle(
        dot,
        _dotRadius,
        Paint()
          ..color = dotRingColor
          ..style = PaintingStyle.stroke
          ..strokeWidth = 2,
      );
    }
  }

  @override
  bool shouldRepaint(_PaceTrendPainter oldDelegate) =>
      series != oldDelegate.series ||
      actualColor != oldDelegate.actualColor ||
      expectedColor != oldDelegate.expectedColor ||
      dotRingColor != oldDelegate.dotRingColor ||
      axisColor != oldDelegate.axisColor;
}

void _drawDashedPolyline(Canvas canvas, List<Offset> points, Color color) {
  if (points.length < 2) return;
  final paint = Paint()
    ..color = color
    ..strokeWidth = 2
    ..strokeCap = StrokeCap.round;
  for (var i = 0; i < points.length - 1; i++) {
    _drawDashedLine(canvas, points[i], points[i + 1], paint);
  }
}

void _drawDashedLine(
  Canvas canvas,
  Offset start,
  Offset end,
  Paint paint, {
  double dashLength = 4,
  double gapLength = 3,
}) {
  final total = (end - start).distance;
  if (total == 0) return;
  final direction = (end - start) / total;
  var drawn = 0.0;
  while (drawn < total) {
    final segEnd = (drawn + dashLength).clamp(0.0, total);
    canvas.drawLine(
      start + direction * drawn,
      start + direction * segEnd,
      paint,
    );
    drawn += dashLength + gapLength;
  }
}
