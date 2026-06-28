import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/data/social_auth_service.dart';
import 'package:raydar_mobile/core/config/app_config.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';
import 'package:raydar_mobile/features/auth/cubit/signup_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/signup_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_footer.dart';
import 'package:url_launcher/url_launcher.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_header.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_nav_link.dart';
import 'package:raydar_mobile/features/auth/widgets/password_strength_indicator.dart';
import 'package:raydar_mobile/features/auth/widgets/password_text_field.dart';
import 'package:raydar_mobile/features/auth/widgets/social_login_buttons.dart';

class SignupScreen extends StatelessWidget {
  const SignupScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => SignupCubit(
        repository: context.read<AuthRepository>(),
        authCubit: context.read<AuthCubit>(),
        socialAuthService: sl<SocialAuthService>(),
      ),
      child: const _SignupView(),
    );
  }
}

class _SignupView extends StatelessWidget {
  const _SignupView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      body: BlocConsumer<SignupCubit, SignupState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: (context, state) {
          if (state.status == SignupStatus.success) {
            final isAuthenticated =
                context.read<AuthCubit>().state.status ==
                AuthStatus.authenticated;
            if (!isAuthenticated) {
              context.go(Routes.emailVerification, extra: state.email.trim());
            }
          }
          final purgeAt = state.pendingDeletionPurgeAt;
          final provider = state.pendingDeletionProvider;
          if (state.status == SignupStatus.pendingDeletion &&
              purgeAt != null &&
              provider != null) {
            context.go(
              Routes.pendingDeletion,
              extra: (
                purgeAt: purgeAt,
                provider: provider,
                email: state.email.trim(),
              ),
            );
          }
        },
        builder: (context, state) {
          return SingleChildScrollView(
            child: SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: AnimatedSwitcher(
                  duration: const Duration(milliseconds: 300),
                  child: state.currentStep == SignupStep.credentials
                      ? KeyedSubtree(
                          key: const ValueKey('credentials'),
                          child: _CredentialsStep(state: state),
                        )
                      : KeyedSubtree(
                          key: const ValueKey('profile'),
                          child: _ProfileStep(state: state),
                        ),
                ),
              ),
            ),
          );
        },
      ),
    );
  }
}

class _CredentialsStep extends StatelessWidget {
  const _CredentialsStep({required this.state});

  final SignupState state;

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<SignupCubit>();
    final isLoading = state.status == SignupStatus.loading;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const AuthHeader(
          title: 'Create Account',
          subtitle: 'Enter your email and password to secure your account',
        ),
        if (state.status == SignupStatus.failure &&
            state.errorMessage != null) ...[
          ErrorBanner(message: state.errorMessage!),
          AppSpacing.verticalLg,
        ],
        AppTextField(
          initialValue: state.email,
          label: 'Email',
          hint: 'name@company.com',
          keyboardType: TextInputType.emailAddress,
          onChanged: cubit.emailChanged,
        ),
        AppSpacing.verticalLg,
        _PasswordSection(state: state),
        AppSpacing.verticalLg,
        PasswordTextField(
          initialValue: state.confirmPassword,
          label: 'Confirm Password',
          hint: 'Repeat password',
          obscureText: state.obscureConfirmPassword,
          onChanged: cubit.confirmPasswordChanged,
          onToggleVisibility: cubit.toggleConfirmPasswordVisibility,
        ),
        AppSpacing.verticalXl,
        SizedBox(
          width: double.infinity,
          child: AppButton(
            onPressed: isLoading || !state.isCredentialsValid
                ? null
                : cubit.signup,
            label: 'Create Account',
            isLoading: isLoading,
          ),
        ),
        AppSpacing.verticalMd,
        SizedBox(
          width: double.infinity,
          child: TextButton(
            onPressed: isLoading ? null : cubit.previousStep,
            child: const Text('Back'),
          ),
        ),
        AppSpacing.verticalXxl,
        const AuthFooter(),
      ],
    );
  }
}

class _ProfileStep extends StatelessWidget {
  const _ProfileStep({required this.state});

  final SignupState state;

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<SignupCubit>();
    final isLoading = state.status == SignupStatus.loading;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const AuthHeader(
          title: 'About You',
          subtitle: 'What should we call you?',
        ),
        if (state.status == SignupStatus.failure &&
            state.errorMessage != null) ...[
          ErrorBanner(message: state.errorMessage!),
          AppSpacing.verticalLg,
        ],
        AppTextField(
          initialValue: state.name,
          label: 'Full Name',
          hint: 'Your name',
          keyboardType: TextInputType.name,
          onChanged: cubit.nameChanged,
        ),
        AppSpacing.verticalLg,
        _TermsCheckbox(
          agreed: state.agreedToTerms,
          onToggle: cubit.toggleTerms,
        ),
        AppSpacing.verticalXl,
        SizedBox(
          width: double.infinity,
          child: AppButton(
            onPressed: !state.isProfileValid ? null : cubit.nextStep,
            label: 'Continue',
          ),
        ),
        SocialLoginButtons(
          onSocialPressed: cubit.signupWithSocial,
          isLoading: isLoading,
        ),
        AppSpacing.verticalXxl,
        AuthNavLink(
          promptText: 'Already have an account? ',
          actionText: 'Log In',
          onTap: () => context.go(Routes.login),
        ),
        const AuthFooter(),
      ],
    );
  }
}

class _PasswordSection extends StatelessWidget {
  const _PasswordSection({required this.state});

  final SignupState state;

  @override
  Widget build(BuildContext context) {
    final cubit = context.read<SignupCubit>();

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PasswordTextField(
          initialValue: state.password,
          label: 'Password',
          hint: 'Enter password',
          obscureText: state.obscurePassword,
          onChanged: cubit.passwordChanged,
          onToggleVisibility: cubit.togglePasswordVisibility,
        ),
        PasswordStrengthIndicator(strength: state.passwordStrength),
      ],
    );
  }
}

class _TermsCheckbox extends StatefulWidget {
  const _TermsCheckbox({required this.agreed, required this.onToggle});

  final bool agreed;
  final ValueChanged<bool> onToggle;

  @override
  State<_TermsCheckbox> createState() => _TermsCheckboxState();
}

class _TermsCheckboxState extends State<_TermsCheckbox> {
  late final TapGestureRecognizer _termsRecognizer;
  late final TapGestureRecognizer _privacyRecognizer;

  @override
  void initState() {
    super.initState();
    _termsRecognizer = TapGestureRecognizer()
      ..onTap = () => _launch(AppConfig.termsUrl);
    _privacyRecognizer = TapGestureRecognizer()
      ..onTap = () => _launch(AppConfig.privacyUrl);
  }

  @override
  void dispose() {
    _termsRecognizer.dispose();
    _privacyRecognizer.dispose();
    super.dispose();
  }

  Future<void> _launch(String url) async {
    final uri = Uri.tryParse(url);
    if (uri != null && uri.hasScheme) {
      await launchUrl(uri, mode: LaunchMode.externalApplication);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(
          width: 20.r,
          height: 20.r,
          child: Checkbox(
            value: widget.agreed,
            onChanged: (v) => widget.onToggle(v ?? false),
            materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
            visualDensity: const VisualDensity(horizontal: -4, vertical: -4),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(2),
            ),
            side: BorderSide(
              color: context.colorScheme.primary.withValues(alpha: 0.2),
              width: 1.5,
            ),
            fillColor: WidgetStateProperty.resolveWith((states) {
              if (states.contains(WidgetState.selected)) {
                return AppColors.accentBlue;
              }
              return context.colorScheme.surfaceContainerLow;
            }),
            checkColor: Colors.white,
          ),
        ),
        AppSpacing.horizontalMd,
        Expanded(
          child: GestureDetector(
            onTap: () => widget.onToggle(!widget.agreed),
            child: Text.rich(
              TextSpan(
                style: context.textTheme.bodySmall?.copyWith(
                  color: context.colorScheme.primary.withValues(alpha: 0.7),
                  height: 1.625,
                ),
                children: [
                  const TextSpan(text: 'I agree to the '),
                  TextSpan(
                    text: 'Terms of Service',
                    recognizer: _termsRecognizer,
                    style: const TextStyle(
                      color: AppColors.accentBlue,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  const TextSpan(text: ' and '),
                  TextSpan(
                    text: 'Privacy Policy',
                    recognizer: _privacyRecognizer,
                    style: const TextStyle(
                      color: AppColors.accentBlue,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  const TextSpan(text: '.'),
                ],
              ),
            ),
          ),
        ),
      ],
    );
  }
}
