import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:url_launcher/url_launcher.dart';

/// Whether the dashboard should show the trial countdown banner.
enum TrialBannerMode { hidden, active }

/// Ring denominator when the trial start date is unknown; the ring clamps so a
/// wrong guess never overflows.
const _fallbackTrialDays = 14;

/// Active while the store free trial is live, hidden otherwise. The trial
/// auto-converts to paid, so there is no post-trial state.
TrialBannerMode resolveTrialBanner(PlusEntitlement? entitlement) {
  if (entitlement != null && entitlement.inTrial) return TrialBannerMode.active;
  return TrialBannerMode.hidden;
}

/// Whole days remaining until [end], rounded up so the final 24h reads "1 day".
int _daysLeft(DateTime end, DateTime now) {
  final remaining = end.difference(now);
  if (remaining.inMinutes <= 0) return 0;
  return (remaining.inMinutes / (60 * 24)).ceil();
}

/// Trial length in whole days from the entitlement's start/end span, falling
/// back to [_fallbackTrialDays] when the start date is absent.
int _trialTotalDays(DateTime? start, DateTime end) {
  if (start == null) return _fallbackTrialDays;
  final total = end.difference(start).inDays;
  return total > 0 ? total : _fallbackTrialDays;
}

/// Opens the store's native manage-subscription page, falling back to the
/// platform's generic subscriptions URL when RevenueCat reports none.
Future<void> _openManageSubscriptions() async {
  final url = await sl<BillingService>().managementUrl() ?? _storeFallbackUrl();
  final uri = Uri.tryParse(url);
  if (uri != null && uri.hasScheme) {
    await launchUrl(uri, mode: LaunchMode.externalApplication);
  }
}

String _storeFallbackUrl() => Platform.isIOS
    ? 'https://apps.apple.com/account/subscriptions'
    : 'https://play.google.com/store/account/subscriptions';

/// Top-of-dashboard Plus trial banner. Self-hides unless the paywall flag is on
/// and the user is in their store free trial, so the dashboard can place it
/// unconditionally. Reads server truth from [EntitlementCubit].
class TrialBanner extends StatelessWidget {
  const TrialBanner({super.key});

  @override
  Widget build(BuildContext context) {
    // Hide the entry point when the flag is off rather than show-then-bounce.
    if (!sl<FeatureFlagsService>().isEnabled(Flag.plusPaywall)) {
      return const SizedBox.shrink();
    }

    final entitlement = context.watch<EntitlementCubit>().state.entitlement;
    if (resolveTrialBanner(entitlement) != TrialBannerMode.active) {
      return const SizedBox.shrink();
    }

    final end = entitlement!.trialEndsAt ?? entitlement.expiresAt;
    // An in-trial entitlement with no known end date is a data inconsistency —
    // hide rather than fabricate a countdown.
    if (end == null) return const SizedBox.shrink();

    final now = DateTime.now();
    final card = _ActiveTrialBanner(
      days: _daysLeft(end, now),
      totalDays: _trialTotalDays(entitlement.trialStartedAt, end),
      // The user already has Plus (in trial), so tap opens the store's native
      // manage-subscription page — not the purchase paywall.
      onTap: _openManageSubscriptions,
    );

    // The banner owns its outer margin so the dashboard places it unconditionally.
    return Padding(
      padding: EdgeInsets.fromLTRB(
        AppSpacing.xl.w,
        AppSpacing.lg.h,
        AppSpacing.xl.w,
        0,
      ),
      child: card,
    );
  }
}

/// Tappable full-width rounded [color] fill with a press ripple.
class _BannerCard extends StatelessWidget {
  const _BannerCard({
    required this.color,
    required this.onTap,
    required this.child,
  });

  final Color color;
  final VoidCallback onTap;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Material(
      color: color,
      borderRadius: BorderRadius.circular(AppSpacing.md.r),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onTap,
        child: SizedBox(width: double.infinity, child: child),
      ),
    );
  }
}

/// Depleting days-left ring, two-line copy, and a chevron.
class _ActiveTrialBanner extends StatelessWidget {
  const _ActiveTrialBanner({
    required this.days,
    required this.totalDays,
    required this.onTap,
  });

  static const double _chevronSize = 20;

  final int days;
  final int totalDays;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final lastDay = days <= 1;
    final title = lastDay
        ? 'Last day of your Plus trial'
        : '$days days left in your Plus trial';
    final subtitle = lastDay
        ? 'Converts to paid tomorrow — cancel anytime.'
        : "You're on Raydar Plus — cancel anytime before it renews.";

    return _BannerCard(
      color: AppColors.accentBlue.withValues(alpha: 0.08),
      onTap: onTap,
      child: Padding(
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.lg.w,
          vertical: AppSpacing.md.h,
        ),
        child: Row(
          children: [
            _DaysRing(days: lastDay ? 1 : days, totalDays: totalDays),
            SizedBox(width: AppSpacing.md.w),
            Expanded(
              child: _BannerText(
                title: title,
                titleColor: context.colorScheme.primary,
                subtitle: subtitle,
                subtitleColor: context.colorScheme.onSurfaceVariant,
              ),
            ),
            SizedBox(width: AppSpacing.sm.w),
            Icon(
              Icons.chevron_right,
              size: _chevronSize.r,
              color: AppColors.accentBlue,
            ),
          ],
        ),
      ),
    );
  }
}

/// Shared title + subline block.
class _BannerText extends StatelessWidget {
  const _BannerText({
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

/// Depleting arc over a faint track with the day number centered.
class _DaysRing extends StatelessWidget {
  const _DaysRing({required this.days, required this.totalDays});

  static const double _size = 40; // overall ring footprint
  static const double _trackSize = 32; // drawn circle diameter
  static const double _stroke = 3; // arc + track width (raw — not scaled)

  final int days;
  final int totalDays;

  @override
  Widget build(BuildContext context) {
    final fraction = (days / totalDays).clamp(0.0, 1.0);
    return SizedBox(
      width: _size.r,
      height: _size.r,
      child: Stack(
        alignment: Alignment.center,
        children: [
          // Decorative — the title already states the day count.
          ExcludeSemantics(
            child: SizedBox(
              width: _trackSize.r,
              height: _trackSize.r,
              child: CircularProgressIndicator(
                value: fraction,
                strokeWidth: _stroke,
                strokeCap: StrokeCap.round,
                backgroundColor: context.colorScheme.primary.withValues(
                  alpha: 0.10,
                ),
                color: AppColors.accentBlue,
              ),
            ),
          ),
          Text(
            '$days',
            style: context.textTheme.labelLarge?.copyWith(
              fontWeight: FontWeight.w700,
              color: AppColors.accentBlue,
            ),
          ),
        ],
      ),
    );
  }
}
