import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/data/social_auth_service.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/login_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/login_state.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_footer.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_header.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_nav_link.dart';
import 'package:raydar_mobile/features/auth/widgets/password_text_field.dart';
import 'package:raydar_mobile/features/auth/widgets/social_login_buttons.dart';

class LoginScreen extends StatelessWidget {
  const LoginScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (context) => LoginCubit(
        repository: context.read<AuthRepository>(),
        authCubit: context.read<AuthCubit>(),
        socialAuthService: sl<SocialAuthService>(),
      ),
      child: const _LoginView(),
    );
  }
}

class _LoginView extends StatelessWidget {
  const _LoginView();

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      body: BlocConsumer<LoginCubit, LoginState>(
        listenWhen: (prev, curr) => prev.status != curr.status,
        listener: (context, state) {
          if (state.status == LoginStatus.emailUnverified) {
            context.go(Routes.emailVerification, extra: state.email.trim());
          }
          final purgeAt = state.pendingDeletionPurgeAt;
          final provider = state.pendingDeletionProvider;
          if (state.status == LoginStatus.pendingDeletion &&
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
          // LoginStatus.success is handled by the router redirect via
          // AuthCubit state change — no explicit navigation needed.
        },
        builder: (context, state) {
          final cubit = context.read<LoginCubit>();
          final isLoading = state.status == LoginStatus.loading;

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

          Widget buildPasswordField() {
            return PasswordTextField(
              label: 'Password',
              hint: 'Enter password',
              obscureText: state.obscurePassword,
              onChanged: cubit.passwordChanged,
              onToggleVisibility: cubit.togglePasswordVisibility,
            );
          }

          Widget buildForgotPassword() {
            return Align(
              alignment: Alignment.centerRight,
              child: GestureDetector(
                onTap: () => context.go(Routes.forgotPassword),
                child: Text(
                  'Forgot password?',
                  style: context.textTheme.bodySmall?.copyWith(
                    color: AppColors.accentBlue,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            );
          }

          Widget buildSubmitButton() {
            return SizedBox(
              width: double.infinity,
              child: AppButton(
                onPressed: isLoading || !state.isFormValid ? null : cubit.login,
                label: 'Log In',
                isLoading: isLoading,
              ),
            );
          }

          Widget buildSocialLogin() {
            return SocialLoginButtons(
              onSocialPressed: cubit.loginWithSocial,
              isLoading: isLoading,
            );
          }

          Widget buildSignupLink() {
            return AuthNavLink(
              promptText: "Don't have an account? ",
              actionText: 'Sign Up',
              onTap: () => context.go(Routes.signup),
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
                      title: 'Welcome Back',
                      subtitle: 'Log in to manage your financial world',
                    ),
                    if (state.status == LoginStatus.failure &&
                        state.errorMessage != null) ...[
                      buildErrorBanner(),
                      AppSpacing.verticalLg,
                    ],
                    buildEmailField(),
                    AppSpacing.verticalLg,
                    buildPasswordField(),
                    AppSpacing.verticalSm,
                    buildForgotPassword(),
                    AppSpacing.verticalXl,
                    buildSubmitButton(),
                    buildSocialLogin(),
                    AppSpacing.verticalXxl,
                    buildSignupLink(),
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
