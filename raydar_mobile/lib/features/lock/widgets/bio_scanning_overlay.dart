import 'dart:ui';

import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/features/lock/widgets/bio_glyph.dart';

/// Frosted full-screen cover shown while a biometric scan is in progress:
/// a lifted tile with the biometric glyph and a pulsing accent ring.
class BioScanningOverlay extends StatefulWidget {
  const BioScanningOverlay({
    required this.kind,
    this.reduceMotion = false,
    super.key,
  });

  final BioGlyphKind kind;
  final bool reduceMotion;

  @override
  State<BioScanningOverlay> createState() => _BioScanningOverlayState();
}

class _BioScanningOverlayState extends State<BioScanningOverlay>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 1400),
    );
    if (!widget.reduceMotion) _controller.repeat();
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Positioned.fill(
      child: BackdropFilter(
        filter: ImageFilter.blur(sigmaX: 8, sigmaY: 8),
        child: ColoredBox(
          color: context.colorScheme.surface.withValues(alpha: 0.88),
          child: Center(
            child: SizedBox(
              width: 116.r,
              height: 116.r,
              child: Stack(
                alignment: Alignment.center,
                children: [
                  if (!widget.reduceMotion)
                    AnimatedBuilder(
                      animation: _controller,
                      builder: (context, _) {
                        final t = _controller.value;
                        return Container(
                          width: 96.r + 20.r * t,
                          height: 96.r + 20.r * t,
                          decoration: BoxDecoration(
                            borderRadius: BorderRadius.circular(28),
                            border: Border.all(
                              color: AppColors.accentBlue.withValues(
                                alpha: (1 - t).clamp(0.0, 1.0),
                              ),
                              width: 2,
                            ),
                          ),
                        );
                      },
                    ),
                  Container(
                    width: 96.r,
                    height: 96.r,
                    decoration: BoxDecoration(
                      color: context.colorScheme.surfaceContainerLowest,
                      borderRadius: BorderRadius.circular(24),
                      boxShadow: [
                        BoxShadow(
                          offset: const Offset(0, 8),
                          blurRadius: 24,
                          color: context.colorScheme.onSurface.withValues(
                            alpha: 0.08,
                          ),
                        ),
                      ],
                    ),
                    alignment: Alignment.center,
                    child: BioGlyph(kind: widget.kind, size: 42.r),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
