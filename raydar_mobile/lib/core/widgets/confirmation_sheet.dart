import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/drag_handle.dart';

/// Modal confirmation bottom sheet for consequential actions (cancel, delete,
/// log out). An accent icon + title + message over a confirm/dismiss pair.
/// Returns `true` only if the user taps confirm.
///
/// Pass [message] for plain body text, or [messageSpans] to emphasise inline
/// terms (e.g. a bolded name). [accentColor] overrides the icon tint when the
/// default error/primary accent doesn't fit (e.g. a non-destructive change).
Future<bool> showConfirmationSheet({
  required BuildContext context,
  required String title,
  String? message,
  List<InlineSpan>? messageSpans,
  required String confirmLabel,
  String cancelLabel = 'Cancel',
  IconData icon = Icons.warning_amber_rounded,
  bool isDestructive = true,
  Color? accentColor,
}) async {
  assert(
    message != null || messageSpans != null,
    'Provide either message or messageSpans',
  );
  final colors = context.colorScheme;
  final text = context.textTheme;
  final accent = accentColor ?? (isDestructive ? colors.error : colors.primary);
  final messageStyle = text.bodyMedium?.copyWith(
    color: colors.onSurfaceVariant,
    height: 1.5,
  );

  final confirmed = await showModalBottomSheet<bool>(
    context: context,
    backgroundColor: Colors.transparent,
    isScrollControlled: true,
    useRootNavigator: true,
    builder: (sheetContext) {
      return Container(
        decoration: BoxDecoration(
          color: colors.surfaceContainerLowest,
          borderRadius: BorderRadius.vertical(top: Radius.circular(32.r)),
        ),
        child: SafeArea(
          child: Padding(
            padding: EdgeInsets.fromLTRB(
              AppSpacing.xl.w,
              0,
              AppSpacing.xl.w,
              AppSpacing.xl.h,
            ),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                const DragHandle(),
                AppSpacing.verticalLg,
                Container(
                  width: 64.r,
                  height: 64.r,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(
                    color: accent.withValues(alpha: 0.1),
                    shape: BoxShape.circle,
                  ),
                  child: Icon(icon, color: accent, size: 32.r),
                ),
                AppSpacing.verticalLg,
                Text(
                  title,
                  textAlign: TextAlign.center,
                  style: text.titleLarge?.copyWith(
                    fontWeight: FontWeight.w700,
                    color: colors.primary,
                  ),
                ),
                AppSpacing.verticalSm,
                if (messageSpans != null)
                  Text.rich(
                    TextSpan(style: messageStyle, children: messageSpans),
                    textAlign: TextAlign.center,
                  )
                else
                  Text(
                    message!,
                    textAlign: TextAlign.center,
                    style: messageStyle,
                  ),
                AppSpacing.verticalXxl,
                SizedBox(
                  width: double.infinity,
                  child: FilledButton(
                    onPressed: () => Navigator.pop(sheetContext, true),
                    style: isDestructive
                        ? FilledButton.styleFrom(
                            backgroundColor: colors.error,
                            foregroundColor: colors.onError,
                          )
                        : null,
                    child: Text(confirmLabel),
                  ),
                ),
                AppSpacing.verticalMd,
                SizedBox(
                  width: double.infinity,
                  child: OutlinedButton(
                    onPressed: () => Navigator.pop(sheetContext, false),
                    child: Text(cancelLabel),
                  ),
                ),
              ],
            ),
          ),
        ),
      );
    },
  );

  return confirmed ?? false;
}
