import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:google_sign_in/google_sign_in.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';
import 'package:raydar_mobile/features/auth/cubit/signup_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/signup_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_footer.dart';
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
        googleSignIn: sl<GoogleSignIn>(),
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
            // Authenticated case (social login) is handled by the router
            // redirect via AuthCubit state change.
          }
        },
        builder: (context, state) {
          final cubit = context.read<SignupCubit>();
          final isLoading = state.status == SignupStatus.loading;

          Widget buildErrorBanner() {
            return ErrorBanner(message: state.errorMessage!);
          }

          Widget buildEmailField() {
            return AppTextField(
              label: 'Email',
              hint: 'name@company.com',
              keyboardType: TextInputType.emailAddress,
              onChanged: cubit.emailChanged,
            );
          }

          Widget buildPasswordSection() {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                PasswordTextField(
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

          Widget buildConfirmPasswordField() {
            return PasswordTextField(
              label: 'Confirm Password',
              hint: 'Repeat password',
              obscureText: state.obscureConfirmPassword,
              onChanged: cubit.confirmPasswordChanged,
              onToggleVisibility: cubit.toggleConfirmPasswordVisibility,
            );
          }

          Widget buildTermsCheckbox() {
            return Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Padding(
                  padding: EdgeInsets.only(top: AppSpacing.xs.h),
                  child: SizedBox(
                    width: 20.r,
                    height: 20.r,
                    child: Checkbox(
                      value: state.agreedToTerms,
                      onChanged: (v) => cubit.toggleTerms(v ?? false),
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(2),
                      ),
                      side: BorderSide(
                        color: context.colorScheme.primary.withValues(
                          alpha: 0.2,
                        ),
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
                ),
                AppSpacing.horizontalMd,
                Expanded(
                  child: GestureDetector(
                    onTap: () => cubit.toggleTerms(!state.agreedToTerms),
                    child: Text.rich(
                      TextSpan(
                        style: context.textTheme.bodySmall?.copyWith(
                          color: context.colorScheme.primary.withValues(
                            alpha: 0.7,
                          ),
                          height: 1.625,
                        ),
                        children: [
                          const TextSpan(text: 'I agree to the '),
                          TextSpan(
                            text: 'Terms of Service',
                            style: TextStyle(
                              color: AppColors.accentBlue,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                          const TextSpan(text: ' and '),
                          TextSpan(
                            text: 'Privacy Policy',
                            style: TextStyle(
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

          Widget buildSubmitButton() {
            return SizedBox(
              width: double.infinity,
              child: AppButton(
                onPressed: isLoading || !state.isFormValid
                    ? null
                    : cubit.signup,
                label: 'Create Account',
                isLoading: isLoading,
              ),
            );
          }

          Widget buildSocialLogin() {
            return SocialLoginButtons(
              onGooglePressed: cubit.signupWithGoogle,
              isLoading: isLoading,
            );
          }

          Widget buildLoginLink() {
            return AuthNavLink(
              promptText: 'Already have an account? ',
              actionText: 'Log In',
              onTap: () => context.go(Routes.login),
            );
          }

          return SingleChildScrollView(
            child: SafeArea(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    const AuthHeader(
                      title: 'Create Account',
                      subtitle: 'Join Raydar to start tracking your finances',
                    ),
                    if (state.status == SignupStatus.failure &&
                        state.errorMessage != null) ...[
                      buildErrorBanner(),
                      AppSpacing.verticalLg,
                    ],
                    buildEmailField(),
                    AppSpacing.verticalLg,
                    buildPasswordSection(),
                    AppSpacing.verticalLg,
                    buildConfirmPasswordField(),
                    AppSpacing.verticalLg,
                    buildTermsCheckbox(),
                    AppSpacing.verticalXl,
                    buildSubmitButton(),
                    buildSocialLogin(),
                    AppSpacing.verticalXxl,
                    buildLoginLink(),
                    const AuthFooter(),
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
