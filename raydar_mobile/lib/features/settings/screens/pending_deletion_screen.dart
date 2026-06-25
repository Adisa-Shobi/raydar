import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:google_sign_in/google_sign_in.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/utils/date_formatter.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';

class PendingDeletionScreen extends StatefulWidget {
  const PendingDeletionScreen({
    required this.purgeAt,
    required this.provider,
    required this.email,
    super.key,
  });

  final DateTime purgeAt;
  final String provider;
  final String email;

  @override
  State<PendingDeletionScreen> createState() => _PendingDeletionScreenState();
}

class _PendingDeletionScreenState extends State<PendingDeletionScreen> {
  final _passwordController = TextEditingController();
  bool _obscurePassword = true;
  bool _isLoading = false;
  bool _showPasswordField = false;
  String? _errorMessage;

  @override
  void dispose() {
    _passwordController.dispose();
    super.dispose();
  }

  bool get _isPasswordAccount => widget.provider == 'custom';

  String get _formattedDate => formatPurgeDate(widget.purgeAt);

  int get _daysRemaining => daysUntil(widget.purgeAt);

  Future<void> _restoreWithPassword() async {
    if (_passwordController.text.isEmpty) return;
    setState(() {
      _isLoading = true;
      _errorMessage = null;
    });
    try {
      final repo = context.read<AuthRepository>();
      final user = await repo.reactivate(
        email: widget.email,
        password: _passwordController.text,
      );
      if (mounted) {
        context.read<AuthCubit>().onAuthenticated(user);
      }
    } on ApiException catch (e) {
      if (mounted) {
        setState(() {
          _errorMessage = e.message;
          _passwordController.clear();
        });
      }
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  Future<void> _restoreWithGoogle() async {
    setState(() {
      _isLoading = true;
      _errorMessage = null;
    });
    final repo = context.read<AuthRepository>();
    try {
      final googleSignIn = sl<GoogleSignIn>();
      try {
        await googleSignIn.signOut();
      } catch (e) {
        AppLogger.warning('Google sign-out before reactivation failed: $e');
      }

      final googleUser = await googleSignIn.signIn();
      if (googleUser == null) {
        if (mounted) setState(() => _isLoading = false);
        return;
      }
      final authCode = googleUser.serverAuthCode;
      if (authCode == null) {
        if (mounted) {
          setState(() {
            _isLoading = false;
            _errorMessage = 'Could not authenticate with Google.';
          });
        }
        return;
      }
      final user = await repo.socialLogin(
        provider: 'google',
        code: authCode,
        reactivate: true,
      );
      if (mounted) {
        context.read<AuthCubit>().onAuthenticated(user);
      }
    } on ApiException catch (e) {
      if (mounted) {
        setState(() {
          _errorMessage = e.message;
        });
      }
    } catch (e, stackTrace) {
      AppLogger.error('Social reactivation failed', e, stackTrace);
      if (mounted) {
        setState(() {
          _errorMessage = 'Sign-in failed. Please try again.';
        });
      }
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  Future<void> _keepDeleting() async {
    await context.read<AuthCubit>().logout();
  }

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;

    return AppScaffold(
      body: SafeArea(
        child: SingleChildScrollView(
          padding: EdgeInsets.fromLTRB(
            AppSpacing.xl.w,
            AppSpacing.xxxl.h,
            AppSpacing.xl.w,
            AppSpacing.xxxl.h,
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Icon(
                Icons.schedule_outlined,
                size: 40.r,
                color: colors.onSurfaceVariant,
              ),
              AppSpacing.verticalLg,
              Text(
                'Deletion scheduled',
                style: context.textTheme.headlineSmall?.copyWith(
                  fontWeight: FontWeight.w700,
                ),
              ),
              AppSpacing.verticalSm,
              Text(
                'Your account is scheduled for permanent deletion on $_formattedDate.',
                style: context.textTheme.bodyLarge?.copyWith(
                  color: colors.onSurfaceVariant,
                ),
              ),
              AppSpacing.verticalXl,
              _DaysRemainingCard(daysRemaining: _daysRemaining),
              AppSpacing.verticalXl,
              _RestoreCallout(),
              if (_errorMessage != null) ...[
                AppSpacing.verticalLg,
                ErrorBanner(message: _errorMessage!),
              ],
              if (_isPasswordAccount && _showPasswordField) ...[
                AppSpacing.verticalXl,
                const SectionLabel('Restore with your password'),
                AppSpacing.verticalMd,
                AppTextField(
                  controller: _passwordController,
                  hint: 'Password',
                  obscureText: _obscurePassword,
                  onChanged: (_) => setState(() {}),
                  suffixIcon: GestureDetector(
                    onTap: () =>
                        setState(() => _obscurePassword = !_obscurePassword),
                    child: Icon(
                      _obscurePassword
                          ? Icons.visibility_outlined
                          : Icons.visibility_off_outlined,
                      size: 20.r,
                    ),
                  ),
                ),
              ],
              AppSpacing.verticalXxl,
              SizedBox(
                width: double.infinity,
                child: _isPasswordAccount
                    ? (_showPasswordField
                          ? FilledButton(
                              onPressed:
                                  _isLoading || _passwordController.text.isEmpty
                                  ? null
                                  : _restoreWithPassword,
                              child: _isLoading
                                  ? SizedBox(
                                      width: 20.r,
                                      height: 20.r,
                                      child: const CircularProgressIndicator(
                                        strokeWidth: 2,
                                      ),
                                    )
                                  : const Text('Restore account'),
                            )
                          : FilledButton(
                              onPressed: _isLoading
                                  ? null
                                  : () => setState(
                                      () => _showPasswordField = true,
                                    ),
                              child: const Text('Restore account'),
                            ))
                    : FilledButton(
                        onPressed: _isLoading ? null : _restoreWithGoogle,
                        child: _isLoading
                            ? SizedBox(
                                width: 20.r,
                                height: 20.r,
                                child: const CircularProgressIndicator(
                                  strokeWidth: 2,
                                ),
                              )
                            : const Text('Restore account'),
                      ),
              ),
              AppSpacing.verticalMd,
              SizedBox(
                width: double.infinity,
                child: TextButton(
                  onPressed: _isLoading ? null : _keepDeleting,
                  child: Text(
                    'Keep deleting',
                    style: context.textTheme.labelLarge?.copyWith(
                      color: colors.onSurfaceVariant,
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _DaysRemainingCard extends StatelessWidget {
  const _DaysRemainingCard({required this.daysRemaining});

  final int daysRemaining;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    return Container(
      width: double.infinity,
      padding: EdgeInsets.all(AppSpacing.lg.w),
      decoration: BoxDecoration(
        color: colors.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(12.r),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            '$daysRemaining',
            style: context.textTheme.displaySmall?.copyWith(
              fontWeight: FontWeight.w700,
              color: colors.onSurface,
            ),
          ),
          Text(
            daysRemaining == 1 ? 'day remaining' : 'days remaining',
            style: context.textTheme.bodySmall?.copyWith(
              color: colors.onSurfaceVariant,
            ),
          ),
        ],
      ),
    );
  }
}

class _RestoreCallout extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: EdgeInsets.all(AppSpacing.md.w),
      decoration: BoxDecoration(
        color: AppColors.confidenceMedium.withAlpha(26),
        border: Border.all(color: AppColors.confidenceMedium.withAlpha(80)),
        borderRadius: BorderRadius.circular(AppSpacing.sm.r),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(
            Icons.info_outline,
            size: 18.r,
            color: AppColors.confidenceMedium,
          ),
          SizedBox(width: AppSpacing.sm.w),
          Expanded(
            child: Text(
              'You can restore your account any time before the deletion date by signing back in and confirming.',
              style: context.textTheme.bodySmall?.copyWith(
                color: context.colorScheme.onSurface,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
