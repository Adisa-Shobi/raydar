import 'package:flutter/material.dart';
import 'package:flutter_svg/flutter_svg.dart';

class AppNetworkImage extends StatelessWidget {
  const AppNetworkImage({
    required this.imageUrl,
    this.fit = BoxFit.contain,
    this.errorBuilder,
    super.key,
  });

  final String imageUrl;
  final BoxFit fit;
  final Widget Function(BuildContext, Object, StackTrace?)? errorBuilder;

  @override
  Widget build(BuildContext context) {
    if (imageUrl.toLowerCase().endsWith('.svg')) {
      return SvgPicture.network(
        imageUrl,
        fit: fit,
        placeholderBuilder: (context) => const SizedBox(),
        errorBuilder: errorBuilder,
      );
    } else {
      return Image.network(imageUrl, fit: fit, errorBuilder: errorBuilder);
    }
  }
}
