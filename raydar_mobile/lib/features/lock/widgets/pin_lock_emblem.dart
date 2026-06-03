import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';

/// Header emblem for the create / change-PIN screens: an enlarged keyhole-style
/// lock icon on a blue-tinted rounded tile. Decorative.
class PinLockEmblem extends StatelessWidget {
  const PinLockEmblem({this.size = 64, super.key});

  /// Edge length of the tile.
  final double size;

  @override
  Widget build(BuildContext context) {
    final tile = size.r;
    return Container(
      width: tile,
      height: tile,
      decoration: BoxDecoration(
        color: AppColors.accentBlue.withValues(alpha: 0.1),
        borderRadius: BorderRadius.circular(16.r),
      ),
      alignment: Alignment.center,
      child: Icon(
        Icons.lock_outline,
        size: tile * 0.5,
        color: AppColors.accentBlue,
      ),
    );
  }
}
