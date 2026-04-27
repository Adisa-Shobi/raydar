import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';

enum BioGlyphKind { face, fingerprint }

class BioGlyph extends StatelessWidget {
  const BioGlyph({required this.kind, this.size = 28, this.color, super.key});

  final BioGlyphKind kind;
  final double size;
  final Color? color;

  @override
  Widget build(BuildContext context) {
    return Icon(
      kind == BioGlyphKind.face ? Icons.face_outlined : Icons.fingerprint,
      size: size,
      color: color ?? context.colorScheme.primary,
    );
  }
}
