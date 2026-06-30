import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/lock/cubit/change_pin_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/change_pin_state.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';
import 'package:raydar_mobile/features/lock/lock_constants.dart';
import 'package:raydar_mobile/features/lock/widgets/lockout_countdown.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_dots.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_keypad.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_lock_emblem.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_screen_header.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_status_text.dart';

class ChangePinScreen extends StatelessWidget {
  const ChangePinScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) =>
          ChangePinCubit(repository: context.read<LockRepository>())..init(),
      child: const _ChangePinView(),
    );
  }
}

class _ChangePinView extends StatelessWidget {
  const _ChangePinView();

  static String _titleFor(ChangePinStep step) => switch (step) {
    ChangePinStep.verifyCurrent => 'Enter your current PIN',
    ChangePinStep.create => 'Create a new PIN',
    ChangePinStep.confirm => 'Confirm your new PIN',
  };

  static String _subtitleFor(ChangePinStep step) => switch (step) {
    ChangePinStep.verifyCurrent => 'Enter your existing 6-digit code',
    ChangePinStep.create => 'Choose a new 6-digit code',
    ChangePinStep.confirm => 'Re-enter your new 6-digit code',
  };

  void _onStatusChange(BuildContext context, ChangePinState state) {
    switch (state.status) {
      case ChangePinStatus.wrongCurrent:
      case ChangePinStatus.mismatch:
        Future.delayed(
          LockConstants.errorResetDelay,
          context.read<ChangePinCubit>().resetAfterError,
        );
      case ChangePinStatus.complete:
        ScaffoldMessenger.of(context)
          ..hideCurrentSnackBar()
          ..showSnackBar(const SnackBar(content: Text('PIN updated')));
        context.pop();
      case ChangePinStatus.idle:
      case ChangePinStatus.verifying:
      case ChangePinStatus.saving:
      case ChangePinStatus.error:
      case ChangePinStatus.lockedOut:
        break;
    }
  }

  @override
  Widget build(BuildContext context) {
    final reduceMotion = MediaQuery.of(context).disableAnimations;

    return AppScaffold(
      showBackButton: true,
      body: BlocConsumer<ChangePinCubit, ChangePinState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: _onStatusChange,
        builder: (context, state) {
          final cubit = context.read<ChangePinCubit>();
          final isError =
              state.status == ChangePinStatus.wrongCurrent ||
              state.status == ChangePinStatus.mismatch;
          final isLoading =
              state.status == ChangePinStatus.verifying ||
              state.status == ChangePinStatus.saving;

          return SafeArea(
            top: false,
            child: Padding(
              padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                crossAxisAlignment: CrossAxisAlignment.center,
                children: [
                  const PinLockEmblem(),
                  AppSpacing.verticalLg,
                  PinScreenHeader(
                    centered: true,
                    title: _titleFor(state.step),
                    subtitle: _subtitleFor(state.step),
                  ),
                  AppSpacing.verticalXxl,
                  PinDots(
                    length: cubit.pinLength,
                    value: state.entry,
                    error: isError,
                    loading: isLoading,
                    reduceMotion: reduceMotion,
                  ),
                  SizedBox(height: AppSpacing.lg.h),
                  if (state.status == ChangePinStatus.lockedOut)
                    LockoutCountdown(until: state.lockoutUntil)
                  else
                    PinStatusText(
                      text: _statusText(state),
                      color: isError
                          ? context.colorScheme.error
                          : context.colorScheme.onSurfaceVariant,
                    ),
                  AppSpacing.verticalXxxl,
                  PinKeypad(
                    onDigit: cubit.enterDigit,
                    onDelete: cubit.deleteDigit,
                    disabled: state.isBusy || isError,
                  ),
                ],
              ),
            ),
          );
        },
      ),
    );
  }

  String _statusText(ChangePinState state) => switch (state.status) {
    ChangePinStatus.wrongCurrent => 'Incorrect PIN. Try again.',
    ChangePinStatus.mismatch => "PINs don't match. Try again.",
    ChangePinStatus.error => 'Could not save PIN. Try again.',
    ChangePinStatus.verifying => 'Checking…',
    ChangePinStatus.saving => 'Saving…',
    _ => '',
  };
}
