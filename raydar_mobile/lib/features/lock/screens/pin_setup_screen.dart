import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_setup_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_setup_state.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_dots.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_keypad.dart';

class PinSetupScreen extends StatelessWidget {
  const PinSetupScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => PinSetupCubit(
        repository: context.read<LockRepository>(),
        lockCubit: context.read<LockCubit>(),
      ),
      child: const _PinSetupView(),
    );
  }
}

class _PinSetupView extends StatelessWidget {
  const _PinSetupView();

  @override
  Widget build(BuildContext context) {
    return PopScope(
      canPop: false,
      child: AppScaffold(
        body: BlocConsumer<PinSetupCubit, PinSetupState>(
          listenWhen: (prev, curr) => prev.status != curr.status,
          listener: (context, state) {
            switch (state.status) {
              case PinSetupStatus.mismatch:
                final cubit = context.read<PinSetupCubit>();
                Future.delayed(
                  const Duration(milliseconds: 700),
                  cubit.resetAfterMismatch,
                );
              case PinSetupStatus.complete:
                context.go(Routes.home);
              case PinSetupStatus.idle:
              case PinSetupStatus.saving:
              case PinSetupStatus.error:
                break;
            }
          },
          builder: (context, state) {
            final cubit = context.read<PinSetupCubit>();
            final isCreating = state.step == PinSetupStep.create;
            final isSaving = state.status == PinSetupStatus.saving;
            final isError = state.status == PinSetupStatus.mismatch;
            final lockState = context.watch<LockCubit>().state;

            Widget buildHeader() {
              return Column(
                children: [
                  Text(
                    isCreating ? 'Create your PIN' : 'Confirm your PIN',
                    style: context.textTheme.headlineSmall?.copyWith(
                      color: context.colorScheme.primary,
                    ),
                    textAlign: TextAlign.center,
                  ),
                  SizedBox(height: AppSpacing.sm.h),
                  Text(
                    isCreating
                        ? 'Pick a 6-digit PIN you\'ll remember.'
                        : 'Re-enter to confirm.',
                    style: context.textTheme.bodyMedium?.copyWith(
                      color: context.colorScheme.onSurfaceVariant,
                    ),
                    textAlign: TextAlign.center,
                  ),
                ],
              );
            }

            Widget buildBiometricToggle() {
              if (!lockState.biometricAvailable) {
                return const SizedBox.shrink();
              }
              return Row(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  Text(
                    'Sign in with biometrics',
                    style: context.textTheme.bodyMedium?.copyWith(
                      color: context.colorScheme.onSurfaceVariant,
                    ),
                  ),
                  SizedBox(width: AppSpacing.sm.w),
                  Switch(
                    value: state.biometricOptIn,
                    onChanged: cubit.toggleBiometricOptIn,
                  ),
                ],
              );
            }

            return SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    AppSpacing.verticalXl,
                    Row(
                      children: [
                        if (!isCreating)
                          IconButton(
                            icon: const Icon(Icons.arrow_back),
                            onPressed: cubit.backToCreate,
                            color: context.colorScheme.onSurface,
                          )
                        else
                          SizedBox(width: 48.w),
                        const Spacer(),
                        SizedBox(width: 48.w),
                      ],
                    ),
                    AppSpacing.verticalXxl,
                    buildHeader(),
                    const Spacer(),
                    Center(
                      child: PinDots(
                        length: cubit.pinLength,
                        value: state.entry,
                        error: isError,
                      ),
                    ),
                    AppSpacing.verticalLg,
                    if (state.errorMessage != null)
                      Padding(
                        padding: EdgeInsets.only(top: AppSpacing.sm.h),
                        child: ErrorBanner(message: state.errorMessage!),
                      ),
                    const Spacer(),
                    buildBiometricToggle(),
                    AppSpacing.verticalXl,
                    Center(
                      child: PinKeypad(
                        onDigit: cubit.enterDigit,
                        onDelete: cubit.deleteDigit,
                        disabled: isSaving,
                      ),
                    ),
                    AppSpacing.verticalXl,
                  ],
                ),
              ),
            );
          },
        ),
      ),
    );
  }
}
