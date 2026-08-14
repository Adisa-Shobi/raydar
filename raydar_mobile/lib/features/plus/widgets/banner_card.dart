import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

/// Tappable full-width rounded [color] fill with a press ripple. Owns its
/// outer dashboard margin so callers can place it unconditionally.
class BannerCard extends StatelessWidget {
  const BannerCard({
    super.key,
    required this.color,
    required this.onTap,
    required this.child,
  });

  final Color color;
  final VoidCallback onTap;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: EdgeInsets.fromLTRB(
        AppSpacing.xl.w,
        AppSpacing.lg.h,
        AppSpacing.xl.w,
        0,
      ),
      child: Material(
        color: color,
        borderRadius: BorderRadius.circular(AppSpacing.md.r),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          onTap: onTap,
          child: SizedBox(width: double.infinity, child: child),
        ),
      ),
    );
  }
}

/// Shared title + subline block used inside a [BannerCard].
class BannerText extends StatelessWidget {
  const BannerText({
    super.key,
    required this.title,
    required this.titleColor,
    required this.subtitle,
    required this.subtitleColor,
  });

  final String title;
  final Color titleColor;
  final String subtitle;
  final Color subtitleColor;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          title,
          maxLines: 2,
          overflow: TextOverflow.ellipsis,
          style: context.textTheme.titleMedium?.copyWith(
            color: titleColor,
            height: 1.3,
          ),
        ),
        SizedBox(height: AppSpacing.xxs.h),
        Text(
          subtitle,
          maxLines: 2,
          overflow: TextOverflow.ellipsis,
          style: context.textTheme.bodySmall?.copyWith(
            color: subtitleColor,
            height: 1.35,
          ),
        ),
      ],
    );
  }
}
