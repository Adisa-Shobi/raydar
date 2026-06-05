import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/app_button.dart';

/// Shared shell for the terminal confirmation screens (success, timeout): a
/// vertically-centered content column above one full-width action button pinned
/// to a safe-area footer.
class ConfirmScaffold extends StatelessWidget {
  const ConfirmScaffold({
    required this.content,
    required this.buttonLabel,
    required this.onButton,
    this.contentPadding,
    super.key,
  });

  final List<Widget> content;
  final String buttonLabel;
  final VoidCallback onButton;
  final EdgeInsetsGeometry? contentPadding;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Expanded(
          child: Padding(
            padding:
                contentPadding ??
                EdgeInsets.symmetric(horizontal: AppSpacing.xxl.w),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              mainAxisAlignment: MainAxisAlignment.center,
              children: content,
            ),
          ),
        ),
        Padding(
          padding: EdgeInsets.fromLTRB(
            AppSpacing.lg.w,
            AppSpacing.md.h,
            AppSpacing.lg.w,
            AppSpacing.lg.h,
          ),
          child: SafeArea(
            top: false,
            child: SizedBox(
              width: double.infinity,
              child: AppButton(label: buttonLabel, onPressed: onButton),
            ),
          ),
        ),
      ],
    );
  }
}

/// Tertiary "confirmed" glyph: a tinted halo with a check. When [solid] the
/// check sits on a filled tertiary inner disc (success); otherwise it's drawn
/// directly on the halo (timeout).
class CheckDisc extends StatelessWidget {
  const CheckDisc({this.size = 80, this.solid = false, super.key});

  final double size;
  final bool solid;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Container(
      width: size.r,
      height: size.r,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        color: colors.tertiary.withValues(alpha: 0.10),
      ),
      child: solid
          ? Container(
              width: (size * 0.7).r,
              height: (size * 0.7).r,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                color: colors.tertiary,
              ),
              child: Icon(
                Icons.check_rounded,
                size: (size * 0.37).r,
                color: colors.onTertiary,
              ),
            )
          : Icon(
              Icons.check_rounded,
              size: (size * 0.5).r,
              color: colors.tertiary,
            ),
    );
  }
}
