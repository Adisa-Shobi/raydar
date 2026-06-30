import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class MoreMenuItem extends StatelessWidget {
  const MoreMenuItem({
    required this.title,
    this.onTap,
    this.trailing,
    super.key,
  });

  final String title;
  final VoidCallback? onTap;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return InkWell(
      onTap: onTap,
      child: Padding(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.xl.w,
          vertical: AppSpacing.lg.h,
        ),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Text(
              title,
              style: context.textTheme.bodyMedium?.copyWith(
                color: colors.onSurface,
              ),
            ),
            if (trailing != null)
              DefaultTextStyle(
                style: context.textTheme.bodyMedium!.copyWith(
                  color: colors.onSurfaceVariant,
                ),
                child: trailing!,
              )
            else if (onTap != null)
              Icon(
                Icons.chevron_right,
                size: 20.r,
                color: colors.onSurfaceVariant,
              ),
          ],
        ),
      ),
    );
  }
}
