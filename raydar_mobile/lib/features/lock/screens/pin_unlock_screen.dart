import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_app_lock/flutter_app_lock.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/initials.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_cubit.dart';
import 'package:raydar_mobile/core/conversion/conversion.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_unlock_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/pin_unlock_state.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';
import 'package:raydar_mobile/features/lock/lock_constants.dart';
import 'package:raydar_mobile/features/lock/services/biometric_service.dart';
import 'package:raydar_mobile/features/lock/widgets/bio_glyph.dart';
import 'package:raydar_mobile/features/lock/widgets/bio_scanning_overlay.dart';
import 'package:raydar_mobile/features/lock/widgets/lockout_countdown.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_dots.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_keypad.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_screen_header.dart';
import 'package:raydar_mobile/features/lock/widgets/pin_status_text.dart';

class PinUnlockScreen extends StatelessWidget {
  const PinUnlockScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) =>
          PinUnlockCubit(repository: context.read<LockRepository>())..init(),
      child: const _PinUnlockView(),
    );
  }
}

class _PinUnlockView extends StatefulWidget {
  const _PinUnlockView();

  @override
  State<_PinUnlockView> createState() => _PinUnlockViewState();
}

class _PinUnlockViewState extends State<_PinUnlockView> {
  static const _promptHold = 'lock';

  @override
  void initState() {
    super.initState();
    // Pause conversion prompts while the lock screen is visible so a modal
    // cannot surface above the PIN entry. Any screen that needs to suppress
    // prompts follows the same pausePresentation / resumePresentation pattern.
    sl<ConversionPromptCubit>().pausePresentation(_promptHold);
    // Re-check biometric enrollment so a changed face/fingerprint drops the opt-in.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) context.read<LockCubit>().revalidateBiometric();
    });
  }

  @override
  void dispose() {
    sl<ConversionPromptCubit>().resumePresentation(_promptHold);
    super.dispose();
  }

  void _onStatusChange(BuildContext context, PinUnlockState state) {
    switch (state.status) {
      case PinUnlockStatus.error:
        HapticFeedback.mediumImpact();
        Future.delayed(
          LockConstants.errorResetDelay,
          context.read<PinUnlockCubit>().reset,
        );
      case PinUnlockStatus.success:
        // Hold briefly so the dots settle, then let AppLock dismiss the lock.
        final appLock = AppLock.of(context);
        Future.delayed(LockConstants.successDwell, () {
          appLock?.didUnlock();
        });
      case PinUnlockStatus.idle:
      case PinUnlockStatus.verifying:
      case PinUnlockStatus.biometricScanning:
      case PinUnlockStatus.lockedOut:
        break;
    }
  }

  Future<void> _confirmLogout(BuildContext context) async {
    final authCubit = context.read<AuthCubit>();
    final appLock = AppLock.of(context);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: const Text('Log out?'),
        content: const Text(
          "You'll be signed out and can set a new PIN after logging back in.",
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: const Text('Log out'),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    // Logout clears the PIN (service_locator) → LockGate disables AppLock;
    // didUnlock pops the lock overlay so the router can route to /login.
    // Always dismiss the overlay, even if logout throws, so the user can't be
    // trapped on the lock screen.
    try {
      await authCubit.logout();
    } finally {
      appLock?.didUnlock();
    }
  }

  @override
  Widget build(BuildContext context) {
    final reduceMotion = MediaQuery.of(context).disableAnimations;

    return AppScaffold(
      body: BlocConsumer<PinUnlockCubit, PinUnlockState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: _onStatusChange,
        builder: (context, state) {
          final cubit = context.read<PinUnlockCubit>();
          final lockState = context.watch<LockCubit>().state;
          final email = context.watch<AuthCubit>().state.userEmail ?? '';
          final name = context.watch<AuthCubit>().state.userName ?? 'User';

          final isError = state.status == PinUnlockStatus.error;
          final isSuccess = state.status == PinUnlockStatus.success;
          final isScanning = state.status == PinUnlockStatus.biometricScanning;
          final isLoading =
              state.status == PinUnlockStatus.verifying || isScanning;

          final showBio =
              lockState.biometricEnabled && lockState.biometricAvailable;
          // Face glyph only for true Face ID; fingerprint covers fingerprint
          // and Android's generic strong/weak ("other") biometrics, which are
          // overwhelmingly fingerprint sensors.
          final bioKind = lockState.biometric == BiometricKind.faceId
              ? BioGlyphKind.face
              : BioGlyphKind.fingerprint;

          return Stack(
            children: [
              SafeArea(
                child: Padding(
                  padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      AppSpacing.verticalXxl,
                      _UnlockHeader(email: email, name: name),
                      AppSpacing.verticalXxl,
                      PinDots(
                        length: cubit.pinLength,
                        value: state.entry,
                        error: isError,
                        success: isSuccess,
                        loading: isLoading,
                        reduceMotion: reduceMotion,
                      ),
                      SizedBox(height: AppSpacing.lg.h),
                      if (state.status == PinUnlockStatus.lockedOut)
                        LockoutCountdown(until: state.lockoutUntil)
                      else
                        PinStatusText(
                          text: _statusText(state.status),
                          color: _statusColor(context, state.status),
                        ),
                      const Spacer(),
                      PinKeypad(
                        onDigit: cubit.enterDigit,
                        onDelete: cubit.deleteDigit,
                        onBiometric: showBio
                            ? () => cubit.tryBiometric()
                            : null,
                        bioKind: bioKind,
                        disabled: state.isBusy,
                      ),
                      SizedBox(height: AppSpacing.xl.h),
                      _LogoutFooter(
                        onTap: state.isBusy
                            ? null
                            : () => _confirmLogout(context),
                      ),
                      AppSpacing.verticalSm,
                    ],
                  ),
                ),
              ),
              if (isScanning)
                BioScanningOverlay(kind: bioKind, reduceMotion: reduceMotion),
            ],
          );
        },
      ),
    );
  }

  String _statusText(PinUnlockStatus status) => switch (status) {
    PinUnlockStatus.success => 'Unlocked',
    PinUnlockStatus.biometricScanning => 'Authenticating…',
    PinUnlockStatus.verifying => 'Checking…',
    PinUnlockStatus.error => 'Incorrect PIN. Try again.',
    _ => 'Enter your 6-digit PIN to continue',
  };

  Color _statusColor(BuildContext context, PinUnlockStatus status) =>
      switch (status) {
        PinUnlockStatus.success => context.colorScheme.tertiary,
        PinUnlockStatus.error => context.colorScheme.error,
        _ => context.colorScheme.onSurfaceVariant,
      };
}

/// Identity header: avatar initials + greeting + the account email.
class _UnlockHeader extends StatelessWidget {
  const _UnlockHeader({required this.email, required this.name});

  final String email;
  final String name;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Container(
          width: 56.r,
          height: 56.r,
          decoration: BoxDecoration(
            color: context.colorScheme.surfaceContainerHigh,
            shape: BoxShape.circle,
          ),
          alignment: Alignment.center,
          child: Text(
            extractInitials(name),
            style: context.textTheme.titleMedium?.copyWith(
              color: context.colorScheme.onSurfaceVariant,
              fontSize: 18.sp,
            ),
          ),
        ),
        SizedBox(height: AppSpacing.xl.h),
        PinScreenHeader(
          title: 'Welcome $name',
          subtitle: email.isEmpty ? null : email,
        ),
      ],
    );
  }
}

/// "Not your account? Log out" — triggers the local logout flow.
class _LogoutFooter extends StatelessWidget {
  const _LogoutFooter({required this.onTap});

  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            'Not your account? ',
            style: context.textTheme.bodyMedium?.copyWith(
              color: context.colorScheme.onSurfaceVariant,
            ),
          ),
          GestureDetector(
            onTap: onTap,
            child: Text(
              'Log out',
              style: context.textTheme.bodyMedium?.copyWith(
                color: AppColors.accentBlue,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
