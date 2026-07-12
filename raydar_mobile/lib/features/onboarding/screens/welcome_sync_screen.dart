import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/welcome_sync_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/welcome_sync_state.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/notifications/notifications.dart';
import 'package:raydar_mobile/features/onboarding/widgets/onboarding_bottom_bar.dart';
import 'package:raydar_mobile/features/onboarding/widgets/step_indicator.dart';

class WelcomeSyncScreen extends StatelessWidget {
  const WelcomeSyncScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => WelcomeSyncCubit(
        jobRepository: context.read<JobRepository>(),
        authCubit: context.read<AuthCubit>(),
        jobPoller: sl<JobPoller>(),
      ),
      child: const _WelcomeSyncView(),
    );
  }
}

class _WelcomeSyncView extends StatefulWidget {
  const _WelcomeSyncView();

  @override
  State<_WelcomeSyncView> createState() => _WelcomeSyncViewState();
}

class _WelcomeSyncViewState extends State<_WelcomeSyncView> {
  @override
  void initState() {
    super.initState();
    // Fire-and-forget: dialog (if any) overlays the scan animation, no need
    // to block on the user's response.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) ensureNotificationPermission(context);
    });
  }

  String _subtitleFor(WelcomeSyncState state) {
    return switch (state.status) {
      WelcomeSyncStatus.scanning => 'Scanning your inbox...',
      WelcomeSyncStatus.scanDone =>
        (state.processedCount ?? 0) > 0 ? 'Scan complete' : 'Inbox scanned',
      WelcomeSyncStatus.scanFailed =>
        state.errorMessage ?? 'Could not scan inbox',
      WelcomeSyncStatus.initial => '', // never rendered
    };
  }

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      bottomNavigationBar: const _BottomBar(),
      body: BlocBuilder<WelcomeSyncCubit, WelcomeSyncState>(
        builder: (context, state) {
          Widget buildHeader() {
            return Row(
              children: [
                GestureDetector(
                  onTap: () => context.go(Routes.onboardingPreferences),
                  child: Icon(
                    Icons.arrow_back,
                    color: context.colorScheme.onSurface,
                  ),
                ),
                const Spacer(),
                const StepIndicator(current: 4, total: 4),
                const Spacer(),
                SizedBox(width: AppSpacing.xl.w),
              ],
            );
          }

          Widget buildTitle() {
            return Column(
              children: [
                Text(
                  'Welcome to Raydar!',
                  style: context.textTheme.headlineSmall?.copyWith(
                    color: context.colorScheme.primary,
                  ),
                  textAlign: TextAlign.center,
                ),
                SizedBox(height: AppSpacing.sm.h),
                AnimatedSwitcher(
                  duration: const Duration(milliseconds: 400),
                  child: Text(
                    _subtitleFor(state),
                    key: ValueKey(state.status),
                    style: context.textTheme.titleSmall?.copyWith(
                      color: context.colorScheme.tertiary,
                    ),
                    textAlign: TextAlign.center,
                  ),
                ),
              ],
            );
          }

          Widget buildRadar() {
            return Center(
              child: RadarSweep(
                size: RadarSweep.defaultSize.r,
                isActive: state.status == WelcomeSyncStatus.scanning,
              ),
            );
          }

          Widget buildTip() {
            return AnimatedSwitcher(
              duration: const Duration(milliseconds: 500),
              child: Text(
                welcomeTips[state.currentTipIndex],
                key: ValueKey(state.currentTipIndex),
                style: context.textTheme.bodyMedium?.copyWith(
                  color: context.colorScheme.onSurfaceVariant,
                  height: 1.5,
                ),
                textAlign: TextAlign.center,
              ),
            );
          }

          Widget buildResult() {
            return Column(
              key: const ValueKey('result'),
              children: [
                Text(
                  '${state.processedCount}',
                  style: context.textTheme.displayMedium?.copyWith(
                    color: context.colorScheme.primary,
                    fontWeight: FontWeight.w700,
                  ),
                ),
                AppSpacing.verticalXs,
                Text(
                  'transaction${state.processedCount == 1 ? '' : 's'} found',
                  style: context.textTheme.bodySmall?.copyWith(
                    color: context.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            );
          }

          final showCount =
              state.status == WelcomeSyncStatus.scanDone &&
              (state.processedCount ?? 0) > 0;

          Widget buildContent() {
            return AnimatedSwitcher(
              duration: const Duration(milliseconds: 500),
              child: showCount ? buildResult() : buildTip(),
            );
          }

          return SafeArea(
            child: Padding(
              padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
              child: Column(
                children: [
                  SizedBox(height: AppSpacing.lg.h),
                  buildHeader(),
                  const Spacer(flex: 2),
                  buildTitle(),
                  SizedBox(height: AppSpacing.xxxl.h),
                  buildRadar(),
                  SizedBox(height: AppSpacing.xxxl.h),
                  buildContent(),
                  const Spacer(flex: 3),
                ],
              ),
            ),
          );
        },
      ),
    );
  }
}

class _BottomBar extends StatelessWidget {
  const _BottomBar();

  @override
  Widget build(BuildContext context) {
    return BlocBuilder<WelcomeSyncCubit, WelcomeSyncState>(
      buildWhen: (prev, curr) => prev.status != curr.status,
      builder: (context, state) {
        final canProceed =
            state.status == WelcomeSyncStatus.scanDone ||
            state.status == WelcomeSyncStatus.scanFailed;
        return OnboardingBottomBar(
          child: SizedBox(
            width: double.infinity,
            child: AppButton(
              label: 'Go to Dashboard',
              onPressed: canProceed
                  ? () async {
                      await context
                          .read<WelcomeSyncCubit>()
                          .completeOnboarding();
                      if (context.mounted) context.go(Routes.home);
                    }
                  : null,
            ),
          ),
        );
      },
    );
  }
}
