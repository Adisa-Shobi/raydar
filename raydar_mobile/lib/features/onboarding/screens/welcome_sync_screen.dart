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
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/onboarding/widgets/onboarding_bottom_bar.dart';
import 'package:raydar_mobile/features/onboarding/widgets/radar_sweep.dart';
import 'package:raydar_mobile/features/onboarding/widgets/step_indicator.dart';

class WelcomeSyncScreen extends StatelessWidget {
  const WelcomeSyncScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => WelcomeSyncCubit(
        onboardingRepository: context.read<OnboardingRepository>(),
        authCubit: context.read<AuthCubit>(),
      ),
      child: const _WelcomeSyncView(),
    );
  }
}

class _WelcomeSyncView extends StatelessWidget {
  const _WelcomeSyncView();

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
                Text(
                  'Setup complete',
                  style: context.textTheme.titleSmall?.copyWith(
                    color: context.colorScheme.tertiary,
                  ),
                  textAlign: TextAlign.center,
                ),
              ],
            );
          }

          Widget buildRadar() {
            return Center(child: RadarSweep(size: RadarSweep.defaultSize.r));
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
                  buildTip(),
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
      buildWhen: (prev, curr) => prev.onboardingMarked != curr.onboardingMarked,
      builder: (context, state) {
        return OnboardingBottomBar(
          child: SizedBox(
            width: double.infinity,
            child: AppButton(
              label: 'Go to Dashboard',
              onPressed: state.onboardingMarked
                  ? () => context.go(Routes.home)
                  : null,
            ),
          ),
        );
      },
    );
  }
}
