import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/analytics/analytics_events.dart';
import 'package:raydar_mobile/core/analytics/analytics_service.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/email_provider.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/app_button.dart';
import 'package:raydar_mobile/core/widgets/app_card.dart';
import 'package:raydar_mobile/core/widgets/drag_handle.dart';
import 'package:raydar_mobile/core/widgets/tinted_callout.dart';

/// Google shows "Google hasn't verified this app" before Raydar completes
/// Google's OAuth verification review. Left unexplained, users read that as
/// unsafe and abandon the connect flow. This gate shows a primer sheet right
/// before the OAuth browser opens, explaining the warning is expected and
/// exactly how to get past it.
///
/// Non-Google providers pass straight through — Google's warning wording
/// doesn't apply to them. Returns `true` if the caller should proceed to
/// launch OAuth, `false` if the user backed out.
Future<bool> maybeShowConnectPrimer(
  BuildContext context,
  EmailProvider provider,
) async {
  final id = (provider.oauthProvider ?? provider.code).toLowerCase();
  final isGoogle = id.contains('google') || id.contains('gmail');
  if (!isGoogle) return true;

  final analytics = sl<AnalyticsService>();
  unawaited(
    analytics.track(AnalyticsEvents.connectPrimerShown, {
      AnalyticsParams.provider: provider.code,
    }),
  );

  final proceed = await _showConnectPrimerSheet(context);

  unawaited(
    analytics.track(
      proceed
          ? AnalyticsEvents.connectPrimerContinued
          : AnalyticsEvents.connectPrimerDismissed,
      {AnalyticsParams.provider: provider.code},
    ),
  );

  return proceed;
}

Future<bool> _showConnectPrimerSheet(BuildContext context) async {
  final colors = context.colorScheme;

  final proceed = await showModalBottomSheet<bool>(
    context: context,
    backgroundColor: Colors.transparent,
    isScrollControlled: true,
    useRootNavigator: true,
    builder: (sheetContext) {
      return Container(
        constraints: BoxConstraints(maxHeight: 0.85.sh),
        decoration: BoxDecoration(
          color: colors.surfaceContainerLowest,
          borderRadius: BorderRadius.vertical(top: Radius.circular(32.r)),
        ),
        child: SafeArea(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              AppSpacing.verticalLg,
              const DragHandle(),
              Flexible(
                child: SingleChildScrollView(
                  padding: EdgeInsets.fromLTRB(
                    AppSpacing.xl.w,
                    0,
                    AppSpacing.xl.w,
                    AppSpacing.lg.h,
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      const _PrimerContent(),
                      AppSpacing.verticalXl,
                      AppButton(
                        label: 'Continue to Google',
                        onPressed: () => Navigator.pop(sheetContext, true),
                      ),
                      AppSpacing.verticalSm,
                      AppButton(
                        label: 'Not now',
                        variant: AppButtonVariant.text,
                        onPressed: () => Navigator.pop(sheetContext, false),
                      ),
                    ],
                  ),
                ),
              ),
            ],
          ),
        ),
      );
    },
  );

  return proceed ?? false;
}

class _PrimerContent extends StatelessWidget {
  const _PrimerContent();

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'Before you continue',
          style: text.titleLarge?.copyWith(
            fontWeight: FontWeight.w700,
            color: colors.primary,
          ),
        ),
        AppSpacing.verticalSm,
        Text(
          "Raydar is still completing Google's review, so you'll see a "
          "screen saying it hasn't verified this app. That's expected. "
          'Raydar only reads your receipts, never posts or shares '
          'anything.',
          style: text.bodyMedium?.copyWith(
            color: colors.onSurfaceVariant,
            height: 1.5,
          ),
        ),
        AppSpacing.verticalLg,
        AppCard(
          padding: EdgeInsets.zero,
          child: ClipRRect(
            borderRadius: BorderRadius.circular(16.r),
            child: Image.asset(
              'assets/images/google_unverified_hint.png',
              fit: BoxFit.cover,
              errorBuilder: (_, _, _) => const SizedBox.shrink(),
            ),
          ),
        ),
        AppSpacing.verticalLg,
        _PrimerStep(
          number: 1,
          textSpans: [
            const TextSpan(text: 'Tap '),
            _bold('Advanced'),
          ],
        ),
        AppSpacing.verticalMd,
        _PrimerStep(
          number: 2,
          textSpans: [
            const TextSpan(text: 'Tap '),
            _bold('Go to Raydar (unsafe)'),
          ],
        ),
        AppSpacing.verticalLg,
        const TintedCallout(
          message:
              '"Unsafe" is just Google\'s label for apps still in review. '
              'Your data stays private.',
        ),
      ],
    );
  }
}

TextSpan _bold(String text) => TextSpan(
  text: text,
  style: const TextStyle(fontWeight: FontWeight.w700),
);

class _PrimerStep extends StatelessWidget {
  const _PrimerStep({required this.number, required this.textSpans});

  final int number;
  final List<InlineSpan> textSpans;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final text = context.textTheme;

    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Container(
          width: 24.r,
          height: 24.r,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: colors.primary.withValues(alpha: 0.1),
            shape: BoxShape.circle,
          ),
          child: Text(
            '$number',
            style: text.labelSmall?.copyWith(
              color: colors.primary,
              fontWeight: FontWeight.w700,
            ),
          ),
        ),
        AppSpacing.horizontalMd,
        Expanded(
          child: Padding(
            padding: EdgeInsets.only(top: 2.h),
            child: Text.rich(
              TextSpan(
                style: text.bodyMedium?.copyWith(color: colors.onSurface),
                children: textSpans,
              ),
            ),
          ),
        ),
      ],
    );
  }
}
