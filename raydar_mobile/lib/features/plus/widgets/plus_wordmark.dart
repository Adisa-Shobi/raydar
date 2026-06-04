import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// The Raydar brand mark — the real `logo.png` asset, the same one the auth
/// screens use. Square, so it scales with `.r`.
class RaydarMark extends StatelessWidget {
  const RaydarMark({this.size = 28, super.key});

  final double size;

  @override
  Widget build(BuildContext context) {
    return Image.asset('assets/images/logo.png', width: size.r, height: size.r);
  }
}

/// Inline lockup: brand mark + "Raydar **Plus**". Type comes from `textTheme`
/// (Inter); only the "Plus" word is emphasized (logotype treatment), and it
/// inherits the family from the parent span so the font stays Inter.
class PlusWordmark extends StatelessWidget {
  const PlusWordmark({
    this.logoSize = 28,
    this.large = false,
    this.color,
    this.showMark = true,
    super.key,
  });

  final double logoSize;

  /// Hero-scale lockup (titleLarge) vs the default inline size (titleMedium).
  final bool large;

  /// Overrides the ink color (e.g. onPrimary when placed on the navy card).
  final Color? color;

  /// Whether to lead with the brand mark. False renders the text lockup alone
  /// (e.g. the Settings promo card, which has no logo).
  final bool showMark;

  @override
  Widget build(BuildContext context) {
    final base =
        (large ? context.textTheme.titleLarge : context.textTheme.titleMedium)
            ?.copyWith(color: color ?? context.colorScheme.primary);
    final lockup = Text.rich(
      TextSpan(
        text: 'Raydar ',
        style: base,
        children: const [
          TextSpan(
            text: 'Plus',
            style: TextStyle(fontWeight: FontWeight.w700),
          ),
        ],
      ),
    );
    if (!showMark) return lockup;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        RaydarMark(size: logoSize),
        AppSpacing.horizontalSm,
        lockup,
      ],
    );
  }
}
