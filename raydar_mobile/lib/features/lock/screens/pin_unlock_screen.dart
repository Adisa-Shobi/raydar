import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_unlock_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_unlock_state.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';
import 'package:raydar_mobile/features/lock/services/biometric_service.dart';
import 'package:raydar_mobile/features/lock/widgets/bio_glyph.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_dots.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_keypad.dart';

class PinUnlockScreen extends StatelessWidget {
  const PinUnlockScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => PinUnlockCubit(
        repository: context.read<LockRepository>(),
        lockCubit: context.read<LockCubit>(),
      )..init(),
      child: const _PinUnlockView(),
    );
  }
}

// Stateful because the lockout countdown needs a per-second ticker;
// pin_setup_screen has no countdown and stays stateless.
class _PinUnlockView extends StatefulWidget {
  const _PinUnlockView();

  @override
  State<_PinUnlockView> createState() => _PinUnlockViewState();
}

class _PinUnlockViewState extends State<_PinUnlockView> {
  Timer? _countdownTicker;

  @override
  void dispose() {
    _countdownTicker?.cancel();
    super.dispose();
  }

  void _onStatusChange(BuildContext context, PinUnlockState state) {
    switch (state.status) {
      case PinUnlockStatus.error:
        Future.delayed(
          const Duration(milliseconds: 700),
          context.read<PinUnlockCubit>().reset,
        );
      case PinUnlockStatus.success:
        context.go(Routes.home);
      case PinUnlockStatus.lockedOut:
        _startTicker();
      case PinUnlockStatus.idle:
      case PinUnlockStatus.verifying:
      case PinUnlockStatus.biometricScanning:
        _stopTicker();
    }
  }

  void _startTicker() {
    if (_countdownTicker != null) return;
    _countdownTicker = Timer.periodic(const Duration(seconds: 1), (_) {
      if (mounted) setState(() {});
    });
  }

  void _stopTicker() {
    _countdownTicker?.cancel();
    _countdownTicker = null;
  }

  @override
  Widget build(BuildContext context) {
    return PopScope(
      canPop: false,
      child: AppScaffold(
        body: BlocConsumer<PinUnlockCubit, PinUnlockState>(
          listenWhen: (prev, curr) => prev.status != curr.status,
          listener: _onStatusChange,
          builder: (context, state) {
            final cubit = context.read<PinUnlockCubit>();
            final lockState = context.watch<LockCubit>().state;
            final user = context.watch<AuthCubit>().state.user;
            final greeting = _greetingFor(user?.email);

            final isError = state.status == PinUnlockStatus.error;
            final isSuccess = state.status == PinUnlockStatus.success;
            final isLockedOut = state.status == PinUnlockStatus.lockedOut;

            final showBio =
                lockState.biometricEnabled && lockState.biometricAvailable;
            final bioKind = lockState.biometric == BiometricKind.fingerprint
                ? BioGlyphKind.fingerprint
                : BioGlyphKind.face;

            String subtitle;
            Color subtitleColor;
            if (isSuccess) {
              subtitle = 'Welcome back';
              subtitleColor = context.colorScheme.tertiary;
            } else if (isLockedOut) {
              final remaining = state.remainingLockout;
              subtitle = remaining.inSeconds <= 0
                  ? 'Try again now.'
                  : 'Too many attempts. Try again in ${_formatRemaining(remaining)}.';
              subtitleColor = context.colorScheme.error;
            } else if (isError) {
              subtitle = 'Incorrect PIN. Try again.';
              subtitleColor = context.colorScheme.error;
            } else {
              subtitle = 'Enter your 6-digit PIN to continue';
              subtitleColor = context.colorScheme.onSurfaceVariant;
            }

            return SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  children: [
                    AppSpacing.verticalXxl,
                    Text(
                      'Welcome back',
                      style: context.textTheme.labelSmall?.copyWith(
                        color: context.colorScheme.onSurfaceVariant,
                        letterSpacing: 1.5,
                      ),
                    ),
                    SizedBox(height: AppSpacing.sm.h),
                    Text(
                      greeting,
                      style: context.textTheme.headlineSmall?.copyWith(
                        color: context.colorScheme.primary,
                      ),
                    ),
                    SizedBox(height: AppSpacing.sm.h),
                    AnimatedDefaultTextStyle(
                      duration: const Duration(milliseconds: 160),
                      style: context.textTheme.bodyMedium!.copyWith(
                        color: subtitleColor,
                      ),
                      child: Text(subtitle),
                    ),
                    const Spacer(),
                    PinDots(
                      length: cubit.pinLength,
                      value: state.entry,
                      error: isError,
                      success: isSuccess,
                    ),
                    const Spacer(),
                    PinKeypad(
                      onDigit: cubit.enterDigit,
                      onDelete: cubit.deleteDigit,
                      onBiometric: showBio ? () => cubit.tryBiometric() : null,
                      bioKind: bioKind,
                      disabled: state.isBusy,
                      // Bio stays live during lockout (PIN-only cooldown).
                      biometricDisabled: isLockedOut ? false : null,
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

  String _greetingFor(String? email) {
    if (email == null || email.isEmpty) return 'Hello';
    final localPart = email.split('@').first;
    if (localPart.isEmpty) return 'Hello';
    final first = localPart[0].toUpperCase();
    return 'Hello, $first${localPart.substring(1)}';
  }

  String _formatRemaining(Duration remaining) {
    final secs = remaining.inSeconds;
    if (secs < 60) return '${secs}s';
    final mins = remaining.inMinutes;
    if (mins < 60) {
      final s = secs % 60;
      return s == 0 ? '${mins}m' : '${mins}m ${s}s';
    }
    final hours = remaining.inHours;
    final m = mins % 60;
    return m == 0 ? '${hours}h' : '${hours}h ${m}m';
  }
}
