import 'package:flutter/widgets.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';

/// Spacing tokens on a 4dp grid.
class AppSpacing {
  AppSpacing._();

  static const double xxs = 2; // half-step, for micro alignment nudges
  static const double xs = 4;
  static const double sm = 8;
  static const double md = 12;
  static const double lg = 16;
  static const double xl = 24;
  static const double xxl = 32;
  static const double xxxl = 48;
  static const double huge = 64;

  // Horizontal SizedBox shortcuts (width-scaled)
  static SizedBox get horizontalXxs => SizedBox(width: xxs.w);
  static SizedBox get horizontalXs => SizedBox(width: xs.w);
  static SizedBox get horizontalSm => SizedBox(width: sm.w);
  static SizedBox get horizontalMd => SizedBox(width: md.w);
  static SizedBox get horizontalLg => SizedBox(width: lg.w);
  static SizedBox get horizontalXl => SizedBox(width: xl.w);
  static SizedBox get horizontalXxl => SizedBox(width: xxl.w);
  static SizedBox get horizontalXxxl => SizedBox(width: xxxl.w);
  static SizedBox get horizontalHuge => SizedBox(width: huge.w);

  // Vertical SizedBox shortcuts (height-scaled)
  static SizedBox get verticalXxs => SizedBox(height: xxs.h);
  static SizedBox get verticalXs => SizedBox(height: xs.h);
  static SizedBox get verticalSm => SizedBox(height: sm.h);
  static SizedBox get verticalMd => SizedBox(height: md.h);
  static SizedBox get verticalLg => SizedBox(height: lg.h);
  static SizedBox get verticalXl => SizedBox(height: xl.h);
  static SizedBox get verticalXxl => SizedBox(height: xxl.h);
  static SizedBox get verticalXxxl => SizedBox(height: xxxl.h);
  static SizedBox get verticalHuge => SizedBox(height: huge.h);
}
