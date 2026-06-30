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
import 'package:raydar_mobile/features/lock/lock_constants.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_dots.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_keypad.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_lock_emblem.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_screen_header.dart';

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

  void _onStatusChange(BuildContext context, PinSetupState state) {
    switch (state.status) {
      case PinSetupStatus.mismatch:
        Future.delayed(
          LockConstants.errorResetDelay,
          context.read<PinSetupCubit>().resetAfterMismatch,
        );
      case PinSetupStatus.complete:
        context.go(Routes.home);
      case PinSetupStatus.idle:
      case PinSetupStatus.saving:
      case PinSetupStatus.error:
        break;
    }
  }

  @override
  Widget build(BuildContext context) {
    final reduceMotion = MediaQuery.of(context).disableAnimations;

    return PopScope(
      canPop: false,
      child: AppScaffold(
        body: BlocConsumer<PinSetupCubit, PinSetupState>(
          listenWhen: (prev, curr) => prev.status != curr.status,
          listener: _onStatusChange,
          builder: (context, state) {
            final cubit = context.read<PinSetupCubit>();
            final isCreating = state.step == PinSetupStep.create;
            final isSaving = state.status == PinSetupStatus.saving;
            final isError = state.status == PinSetupStatus.mismatch;

            return SafeArea(
              child: Stack(
                children: [
                  Padding(
                    padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                    child: Column(
                      mainAxisAlignment: MainAxisAlignment.center,
                      crossAxisAlignment: CrossAxisAlignment.center,
                      children: [
                        const PinLockEmblem(),
                        AppSpacing.verticalLg,
                        PinScreenHeader(
                          centered: true,
                          title: isCreating
                              ? 'Create your PIN'
                              : 'Confirm your PIN',
                          subtitle: isCreating
                              ? "Pick a 6-digit PIN you'll remember."
                              : 'Re-enter to confirm.',
                        ),
                        AppSpacing.verticalXxl,
                        PinDots(
                          length: cubit.pinLength,
                          value: state.entry,
                          error: isError,
                          reduceMotion: reduceMotion,
                        ),
                        if (state.errorMessage != null) ...[
                          AppSpacing.verticalLg,
                          ErrorBanner(message: state.errorMessage!),
                        ],
                        AppSpacing.verticalXxxl,
                        PinKeypad(
                          onDigit: cubit.enterDigit,
                          onDelete: cubit.deleteDigit,
                          disabled: isSaving,
                        ),
                      ],
                    ),
                  ),
                  // Back to the create step — floated so it costs no layout height.
                  if (!isCreating)
                    Align(
                      alignment: Alignment.topLeft,
                      child: IconButton(
                        icon: const Icon(Icons.arrow_back),
                        onPressed: cubit.backToCreate,
                        color: context.colorScheme.onSurface,
                      ),
                    ),
                ],
              ),
            );
          },
        ),
      ),
    );
  }
}
