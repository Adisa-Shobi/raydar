import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class TemplateCard extends StatelessWidget {
  const TemplateCard({
    required this.template,
    required this.isSelected,
    required this.onTap,
    super.key,
  });

  final SenderTemplate template;
  final bool isSelected;
  final VoidCallback onTap;

  String get _initials {
    final name = template.providerName;
    if (name.isEmpty) return '??';
    final words = name.split(' ');
    if (words.length >= 2) {
      return '${words[0][0]}${words[1][0]}'.toUpperCase();
    }
    return name.substring(0, name.length.clamp(0, 2)).toUpperCase();
  }

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return GestureDetector(
      onTap: onTap,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 200),
        padding: EdgeInsets.all(AppSpacing.md.r),
        decoration: BoxDecoration(
          color: colors.surfaceContainerLowest,
          borderRadius: BorderRadius.circular(12.r),
          border: Border.all(
            color: isSelected
                ? AppColors.accentBlue
                : colors.outlineVariant.withValues(alpha: 0.15),
            width: isSelected ? 2 : 1,
          ),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                _Avatar(
                  initials: _initials,
                  logoUrl: template.logoUrl,
                  isSelected: isSelected,
                ),
                const Spacer(),
                if (isSelected)
                  Container(
                    width: 20.r,
                    height: 20.r,
                    decoration: const BoxDecoration(
                      color: AppColors.accentBlue,
                      shape: BoxShape.circle,
                    ),
                    child: Icon(
                      Icons.check,
                      color: colors.onPrimary,
                      size: 14.r,
                    ),
                  ),
              ],
            ),
            SizedBox(height: AppSpacing.sm.h),
            Text(
              template.providerName,
              style: text.bodyMedium?.copyWith(color: colors.onSurface),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
            ),
            SizedBox(height: AppSpacing.xs.h),
            Text(
              template.senderEmail,
              style: text.labelSmall?.copyWith(
                color: colors.onSurfaceVariant,
                fontWeight: FontWeight.w400,
              ),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
            ),
          ],
        ),
      ),
    );
  }
}

class _Avatar extends StatelessWidget {
  const _Avatar({
    required this.initials,
    required this.isSelected,
    this.logoUrl,
  });

  final String initials;
  final String? logoUrl;
  final bool isSelected;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return Container(
      width: 40.r,
      height: 40.r,
      clipBehavior: Clip.antiAlias,
      decoration: BoxDecoration(
        color: colors.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(8.r),
      ),
      child: logoUrl != null
          ? Image.network(
              logoUrl!,
              fit: BoxFit.contain,
              errorBuilder: (_, _, _) =>
                  _InitialsContent(initials: initials, isSelected: isSelected),
            )
          : _InitialsContent(initials: initials, isSelected: isSelected),
    );
  }
}

class _InitialsContent extends StatelessWidget {
  const _InitialsContent({required this.initials, required this.isSelected});

  final String initials;
  final bool isSelected;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Text(
        initials,
        style: context.textTheme.labelSmall?.copyWith(
          color: context.colorScheme.onSurfaceVariant,
        ),
      ),
    );
  }
}
