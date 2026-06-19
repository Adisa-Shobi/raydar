import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/conversion/cubit/conversion_prompt_state.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/plus/widgets/plus_wordmark.dart';
import 'package:raydar_mobile/features/plus/widgets/upgrade_prompt_copy.dart';

// Standard Material minimum tap target; keep in sync with _kDismissSize in
// upgrade_prompt_banner.dart.
const double _kDismissSize = 44;

/// User's response to the upgrade prompt modal.
enum UpgradePromptAction {
  /// Primary CTA — caller should open the paywall.
  upgrade,

  /// "Remind me later" — caller should snooze for 3 days.
  remindLater,

  /// X dismiss — caller should record a show (14-day cooldown).
  dismiss,
}

/// Shows the upgrade prompt as a 70%-height bottom sheet. Returns the user's
/// chosen action; the caller orchestrates the paywall and snooze.
Future<UpgradePromptAction> showUpgradePromptModal(
  BuildContext context, {
  required PromptRequest request,
}) async {
  final action = await showModalBottomSheet<UpgradePromptAction>(
    context: context,
    useRootNavigator: true,
    isScrollControlled: true,
    backgroundColor: Colors.transparent,
    builder: (_) => _UpgradePromptSheet(request: request),
  );
  return action ?? UpgradePromptAction.dismiss;
}

class _UpgradePromptSheet extends StatelessWidget {
  const _UpgradePromptSheet({required this.request});

  final PromptRequest request;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;
    final copy = UpgradePromptCopy.forTrigger(request.triggerId);

    void pop(UpgradePromptAction action) => Navigator.of(context).pop(action);

    return SizedBox(
      height: MediaQuery.sizeOf(context).height * 0.70,
      child: Container(
        decoration: BoxDecoration(
          color: colors.surface,
          borderRadius: BorderRadius.vertical(top: Radius.circular(22.r)),
        ),
        clipBehavior: Clip.antiAlias,
        child: SafeArea(
          top: false,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const DragHandle(),
              Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.lg.w),
                child: Row(
                  children: [
                    const PlusWordmark(),
                    const Spacer(),
                    Semantics(
                      label: 'Dismiss',
                      button: true,
                      child: SizedBox(
                        width: _kDismissSize.r,
                        height: _kDismissSize.r,
                        child: IconButton(
                          icon: const Icon(Icons.close),
                          iconSize: 20.r,
                          color: colors.onSurfaceVariant,
                          onPressed: () => pop(UpgradePromptAction.dismiss),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
              Expanded(
                child: SingleChildScrollView(
                  padding: EdgeInsets.fromLTRB(
                    AppSpacing.xl.w,
                    AppSpacing.xl.h,
                    AppSpacing.xl.w,
                    0,
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        copy.headline,
                        style: text.headlineSmall?.copyWith(
                          fontWeight: FontWeight.w500,
                          height: 1.25,
                          letterSpacing: -0.3, // optical tightening
                          color: colors.primary,
                        ),
                      ),
                      SizedBox(height: AppSpacing.xl.h),
                      _ContextCallout(
                        glyph: copy.glyph,
                        contextLine: request.contextLine,
                      ),
                      SizedBox(height: AppSpacing.xl.h),
                      Text(
                        copy.valueProp,
                        style: text.bodyLarge?.copyWith(
                          color: colors.onSurfaceVariant,
                          height: 1.5,
                          letterSpacing: 0,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
              Padding(
                padding: EdgeInsets.fromLTRB(
                  AppSpacing.xl.w,
                  AppSpacing.md.h,
                  AppSpacing.xl.w,
                  AppSpacing.lg.h,
                ),
                child: Column(
                  children: [
                    SizedBox(
                      width: double.infinity,
                      height: 52.h,
                      child: AppButton(
                        label: 'Upgrade to Plus',
                        onPressed: () => pop(UpgradePromptAction.upgrade),
                      ),
                    ),
                    SizedBox(height: AppSpacing.sm.h),
                    SizedBox(
                      width: double.infinity,
                      height: _kDismissSize.h,
                      child: AppButton(
                        label: 'Remind me later',
                        variant: AppButtonVariant.text,
                        foregroundColor: AppColors.accentBlue,
                        onPressed: () => pop(UpgradePromptAction.remindLater),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _ContextCallout extends StatelessWidget {
  const _ContextCallout({required this.glyph, required this.contextLine});

  final IconData glyph;
  final String contextLine;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Container(
      width: double.infinity,
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.lg.w,
        vertical: AppSpacing.md.h,
      ),
      decoration: BoxDecoration(
        color: AppColors.accentBlue.withValues(alpha: 0.10),
        borderRadius: BorderRadius.circular(AppSpacing.md.r),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: EdgeInsets.only(top: 1.h),
            child: ExcludeSemantics(
              child: Icon(glyph, size: 22.r, color: AppColors.accentBlue),
            ),
          ),
          SizedBox(width: AppSpacing.md.w),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'WHAT WE FOUND',
                  style: text.labelSmall?.copyWith(
                    letterSpacing: 1.54, // all-caps tracking
                    color: AppColors.accentBlue,
                  ),
                ),
                SizedBox(height: AppSpacing.xs.h),
                Text(
                  contextLine,
                  style: text.titleMedium?.copyWith(
                    height: 1.4,
                    color: colors.primary,
                    letterSpacing: -0.08, // optical tightening
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
