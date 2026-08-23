import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/senders/cubit/discover_senders_cubit.dart';
import 'package:raydar_mobile/features/senders/cubit/discover_senders_state.dart';
import 'package:raydar_mobile/features/senders/data/discovery_cache_store.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/features/senders/widgets/discover_senders_body.dart';

/// Settings entry point for adding banks: cache-first, explicit rescan,
/// rate-limit aware. See `manage_senders_screen.dart`'s "Add Bank" action.
class DiscoverSendersScreen extends StatelessWidget {
  const DiscoverSendersScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => DiscoverSendersCubit(
        senderRepository: context.read<SenderRepository>(),
        jobRepository: context.read<JobRepository>(),
        jobPoller: sl<JobPoller>(),
        cacheStore: sl<DiscoveryCacheStore>(),
        triggerScanOnSuccess: true,
      ),
      child: const _DiscoverSendersView(),
    );
  }
}

class _DiscoverSendersView extends StatelessWidget {
  const _DiscoverSendersView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      title: 'Add Banks',
      showBackButton: true,
      bottomNavigationBar: const _BottomBar(),
      body: BlocConsumer<DiscoverSendersCubit, DiscoverSendersState>(
        listenWhen: (prev, curr) =>
            prev.status != curr.status ||
            prev.errorMessage != curr.errorMessage,
        listener: (context, state) {
          if (state.status == DiscoverSendersStatus.done) context.pop();
          if (state.status == DiscoverSendersStatus.failure &&
              state.errorMessage != null) {
            ScaffoldMessenger.of(
              context,
            ).showSnackBar(SnackBar(content: Text(state.errorMessage!)));
          }
        },
        buildWhen: (prev, curr) =>
            prev.status != curr.status ||
            prev.candidates != curr.candidates ||
            prev.manualSenders != curr.manualSenders ||
            prev.selectedEmails != curr.selectedEmails ||
            prev.lastDiscoveredAt != curr.lastDiscoveredAt ||
            prev.retryAfterUntil != curr.retryAfterUntil ||
            (curr.status == DiscoverSendersStatus.discovering &&
                prev.discoveryProgress != curr.discoveryProgress),
        builder: (context, state) {
          final isNeverScanned =
              state.lastDiscoveredAt == null && state.candidates.isEmpty;

          return SingleChildScrollView(
            child: SafeArea(
              top: false,
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    AppSpacing.verticalLg,
                    const _ScanHeader(),
                    AppSpacing.verticalLg,
                    if (state.status == DiscoverSendersStatus.scanFailed &&
                        state.errorMessage != null)
                      Padding(
                        padding: EdgeInsets.only(bottom: AppSpacing.lg.h),
                        child: ErrorBanner(message: state.errorMessage!),
                      ),
                    if (state.isSubmitting)
                      Padding(
                        padding: EdgeInsets.only(bottom: AppSpacing.lg.h),
                        child: LinearStatusIndicator(
                          title: state.status == DiscoverSendersStatus.scanning
                              ? 'Scanning your inbox'
                              : 'Adding your banks',
                          subtitle:
                              state.status == DiscoverSendersStatus.scanning
                              ? 'Almost there'
                              : 'Setting up your senders',
                          progress:
                              state.status == DiscoverSendersStatus.scanning
                              ? 1
                              : 0.5,
                          disclaimer: "It's safe to leave this screen.",
                        ),
                      ),
                    if (isNeverScanned &&
                        state.status != DiscoverSendersStatus.discovering) ...[
                      const StatusMessage(
                        icon: Icons.mail_outline,
                        title: 'Find banks in your inbox',
                        subtitle:
                            "We'll see who's been emailing you and match "
                            'them to banks we know.',
                      ),
                      AppSpacing.verticalLg,
                    ],
                    DiscoverSendersBody(state: state),
                    SizedBox(height: 100.h),
                  ],
                ),
              ),
            ),
          );
        },
      ),
    );
  }
}

class _ScanHeader extends StatefulWidget {
  const _ScanHeader();

  @override
  State<_ScanHeader> createState() => _ScanHeaderState();
}

class _ScanHeaderState extends State<_ScanHeader> {
  Timer? _ticker;

  @override
  void dispose() {
    _ticker?.cancel();
    super.dispose();
  }

  void _ensureTicking(bool shouldTick) {
    if (shouldTick && _ticker == null) {
      _ticker = Timer.periodic(const Duration(seconds: 1), (_) {
        if (mounted) setState(() {});
      });
    } else if (!shouldTick && _ticker != null) {
      _ticker!.cancel();
      _ticker = null;
    }
  }

  @override
  Widget build(BuildContext context) {
    return BlocBuilder<DiscoverSendersCubit, DiscoverSendersState>(
      builder: (context, state) {
        final cubit = context.read<DiscoverSendersCubit>();
        final colors = context.colorScheme;
        final coolingDown = state.isCoolingDown();
        _ensureTicking(coolingDown);

        return Row(
          children: [
            Expanded(
              child: Text(
                lastScannedLabel(state.lastDiscoveredAt),
                style: context.textTheme.bodySmall?.copyWith(
                  color: colors.onSurfaceVariant,
                ),
              ),
            ),
            AppButton(
              label: coolingDown
                  ? 'Scan again in ${minutesLeft(state.retryAfterUntil)} min'
                  : 'Scan inbox',
              variant: AppButtonVariant.outlined,
              onPressed: coolingDown || state.isBusy ? null : cubit.discover,
            ),
          ],
        );
      },
    );
  }
}

class _BottomBar extends StatelessWidget {
  const _BottomBar();

  @override
  Widget build(BuildContext context) {
    return BlocBuilder<DiscoverSendersCubit, DiscoverSendersState>(
      buildWhen: (prev, curr) =>
          prev.totalSelected != curr.totalSelected ||
          prev.status != curr.status,
      builder: (context, state) {
        final cubit = context.read<DiscoverSendersCubit>();
        final isScanFailed = state.status == DiscoverSendersStatus.scanFailed;
        final isDiscovering = state.status == DiscoverSendersStatus.discovering;
        return SafeArea(
          child: Padding(
            padding: EdgeInsets.all(AppSpacing.lg.r),
            child: AppButton(
              label: isScanFailed
                  ? 'Done'
                  : state.totalSelected > 0
                  ? 'Add (${state.totalSelected}) Banks'
                  : 'Add Banks',
              isLoading: state.isSubmitting,
              onPressed: isScanFailed
                  ? cubit.skip
                  : (state.isSubmitting ||
                            isDiscovering ||
                            state.totalSelected == 0
                        ? null
                        : cubit.proceed),
            ),
          ),
        );
      },
    );
  }
}
