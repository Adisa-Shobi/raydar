import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/analytics/analytics_service.dart';
import 'package:raydar_mobile/core/analytics/analytics_events.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/feature_flags/feature_flags.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/plus/cubit/plus_paywall_cubit.dart';
import 'package:raydar_mobile/features/plus/cubit/plus_paywall_state.dart';
import 'package:raydar_mobile/features/plus/widgets/confirm_activating.dart';
import 'package:raydar_mobile/features/plus/widgets/confirm_success.dart';
import 'package:raydar_mobile/features/plus/widgets/confirm_timeout.dart';
import 'package:raydar_mobile/features/plus/widgets/offer_body.dart';
import 'package:raydar_mobile/features/plus/widgets/paywall_skeleton.dart';
import 'package:raydar_mobile/features/plus/widgets/paywall_top_bar.dart';

/// Presents the Plus paywall as a tall modal sheet. Returns true when a sheet
/// was actually shown (resolves on dismissal), false when the paywall flag is
/// off. Callers must not record a show until this returns true.
///
/// [contextLine] is the hero pill text; [analyticsContext] is the tracked slug.
Future<bool> showPlusPaywall(
  BuildContext context, {
  String? contextLine,
  String? analyticsContext,
}) async {
  // Defense-in-depth: entry points are gated, so reaching here with the flag
  // off is a caller bug.
  if (!sl<FeatureFlagsService>().isEnabled(Flag.plusPaywall)) {
    AppLogger.warning('showPlusPaywall called while Flag.plusPaywall is off');
    return false;
  }
  unawaited(
    sl<AnalyticsService>().track(AnalyticsEvents.paywallViewed, {
      AnalyticsParams.context: ?analyticsContext,
    }),
  );
  await showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    useRootNavigator: true,
    backgroundColor: Colors.transparent,
    builder: (_) => BlocProvider(
      create: (_) => PlusPaywallCubit(
        billing: sl<BillingService>(),
        repository: sl<BillingRepository>(),
        featureFlags: sl<FeatureFlagsService>(),
        contextLine: contextLine,
      )..load(),
      child: const PlusPaywallScreen(),
    ),
  );
  return true;
}

class PlusPaywallScreen extends StatelessWidget {
  const PlusPaywallScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Container(
      height: 0.94.sh,
      decoration: BoxDecoration(
        color: colors.surface,
        borderRadius: BorderRadius.vertical(top: Radius.circular(22.r)),
      ),
      clipBehavior: Clip.antiAlias,
      child: BlocConsumer<PlusPaywallCubit, PlusPaywallState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: (context, state) {
          // Purchase/restore confirmed (or optimistically closed) → sync the
          // app-wide entitlement so Settings + gating reflect it immediately.
          if (state.status == PlusPaywallStatus.success ||
              state.status == PlusPaywallStatus.timeout) {
            sl<EntitlementCubit>().refresh();
          }
        },
        builder: (context, state) {
          return PopScope(
            canPop: state.isDismissible,
            child: Column(
              children: [
                const DragHandle(),
                Expanded(child: _body(context, state)),
              ],
            ),
          );
        },
      ),
    );
  }

  Widget _body(BuildContext context, PlusPaywallState state) {
    final cubit = context.read<PlusPaywallCubit>();
    void close() => Navigator.of(context).pop();
    switch (state.status) {
      case PlusPaywallStatus.loading:
        return Column(
          children: [
            PaywallTopBar(onClose: close),
            const Expanded(child: PaywallSkeleton()),
          ],
        );
      case PlusPaywallStatus.noOfferings:
        return Column(
          children: [
            PaywallTopBar(onClose: close),
            Expanded(
              child: StatusMessage(
                icon: Icons.cloud_off_outlined,
                title: "Plus isn't available right now",
                subtitle:
                    "We couldn't reach the store. Check your connection and "
                    'try again in a moment.',
                actionLabel: 'Retry',
                actionVariant: AppButtonVariant.tonal,
                onAction: cubit.load,
              ),
            ),
          ],
        );
      case PlusPaywallStatus.activating:
        return const ConfirmActivating();
      case PlusPaywallStatus.pending:
        return Column(
          children: [
            PaywallTopBar(onClose: close),
            const Expanded(child: ConfirmActivating(pending: true)),
          ],
        );
      case PlusPaywallStatus.success:
        return ConfirmSuccess(
          planLabel: _planLabel(state),
          inTrial: state.successInTrial,
          dateLabel: state.expiryDateLabel,
          onContinue: close,
        );
      case PlusPaywallStatus.timeout:
        return ConfirmTimeout(onDone: close);
      case PlusPaywallStatus.loaded:
      case PlusPaywallStatus.purchasing:
      case PlusPaywallStatus.failed:
        return PaywallOfferBody(state: state);
    }
  }

  String _planLabel(PlusPaywallState state) {
    final pkg = state.selectedPackage;
    final price = pkg?.storeProduct.priceString ?? '';
    final period = state.plan == PlusPlan.annual ? '/yr' : '/mo';
    final name = state.plan == PlusPlan.annual ? 'Annual' : 'Monthly';
    final suffix = state.successInTrial ? ' after trial' : '';
    return '$name · $price$period$suffix';
  }
}
