import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/conversion/cubit/conversion_prompt_state.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/features/plus/widgets/upgrade_prompt_copy.dart';

// Standard Material minimum tap target; keep in sync with _kDismissSize in
// upgrade_prompt_modal.dart.
const double _kDismissSize = 44;

/// Bottom-anchored nudge banner for banner-style conversion prompts. Place
/// inside a [Positioned] overlay in the root [Stack]; it survives navigation.
///
/// [onTap] should open the paywall. [onDismiss] should record the show and
/// release the cubit slot. Both are handled by the root listener in app.dart.
class UpgradePromptBanner extends StatelessWidget {
  const UpgradePromptBanner({
    required this.request,
    required this.onTap,
    required this.onDismiss,
    super.key,
  });

  final PromptRequest request;
  final VoidCallback onTap;
  final VoidCallback onDismiss;

  static const double _glyphTileSize = 38;
  static const double _glyphTileRadius = 10;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;
    final copy = UpgradePromptCopy.forTrigger(request.triggerId);

    return DecoratedBox(
      decoration: BoxDecoration(
        color: colors.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(AppSpacing.md.r),
        border: Border.all(color: colors.outlineVariant.withValues(alpha: 0.5)),
        boxShadow: [
          BoxShadow(
            color: AppColors.primary.withValues(alpha: 0.06),
            blurRadius: 8,
            offset: const Offset(0, 2),
          ),
        ],
      ),
      child: ClipRRect(
        borderRadius: BorderRadius.circular(AppSpacing.md.r),
        child: Material(
          color: Colors.transparent,
          child: InkWell(
            onTap: onTap,
            child: Padding(
              padding: EdgeInsets.all(AppSpacing.md.r),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  // Decorative glyph — excluded from the a11y tree.
                  ExcludeSemantics(
                    child: Container(
                      width: _glyphTileSize.r,
                      height: _glyphTileSize.r,
                      decoration: BoxDecoration(
                        color: AppColors.accentBlue.withValues(alpha: 0.10),
                        borderRadius: BorderRadius.circular(_glyphTileRadius.r),
                      ),
                      child: Icon(
                        copy.glyph,
                        size: 21.r,
                        color: AppColors.accentBlue,
                      ),
                    ),
                  ),
                  SizedBox(width: AppSpacing.md.w),
                  // InkWell inherits descendant text as its semantic label,
                  // so no explicit Semantics wrapper is needed here.
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          request.contextLine,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                          style: text.bodyMedium?.copyWith(
                            color: colors.primary,
                            height: 1.3,
                            letterSpacing: -0.07, // optical tightening
                          ),
                        ),
                        SizedBox(height: AppSpacing.xs.h),
                        Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Text(
                              'Upgrade to Plus',
                              style: text.labelLarge?.copyWith(
                                color: AppColors.accentBlue,
                              ),
                            ),
                            SizedBox(width: AppSpacing.xs.w),
                            ExcludeSemantics(
                              child: Icon(
                                Icons.chevron_right_rounded,
                                size: 15.r,
                                color: AppColors.accentBlue,
                              ),
                            ),
                          ],
                        ),
                      ],
                    ),
                  ),
                  // Separate tap target — GestureDetector absorbs the dismiss
                  // tap before it reaches the outer InkWell. Do not replace
                  // with InkWell.
                  SizedBox(
                    width: _kDismissSize.r,
                    height: _kDismissSize.r,
                    child: Semantics(
                      label: 'Dismiss',
                      button: true,
                      child: GestureDetector(
                        onTap: onDismiss,
                        behavior: HitTestBehavior.opaque,
                        child: Center(
                          child: Icon(
                            Icons.close,
                            size: 18.r,
                            color: colors.onSurfaceVariant,
                          ),
                        ),
                      ),
                    ),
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
