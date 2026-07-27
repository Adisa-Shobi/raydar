import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/storage/storage.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';
import 'package:raydar_mobile/features/auth/widgets/auth_nav_link.dart';
import 'package:raydar_mobile/features/onboarding/widgets/onboarding_bottom_bar.dart';
import 'package:raydar_mobile/features/welcome/widgets/currency_showcase.dart';
import 'package:raydar_mobile/features/welcome/widgets/hook_page.dart';
import 'package:raydar_mobile/features/welcome/widgets/preview_dashboard.dart';
import 'package:raydar_mobile/features/welcome/widgets/trust_page.dart';
import 'package:raydar_mobile/features/welcome/widgets/welcome_dots.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// Pre-signin welcome carousel: 4 skippable screens explaining the app
/// before handing off to signup. No cubit — local page index is the only
/// state, and the "seen" flag is a single SharedPreferences bool.
class WelcomeScreen extends StatefulWidget {
  const WelcomeScreen({super.key});

  @override
  State<WelcomeScreen> createState() => _WelcomeScreenState();
}

class _WelcomeScreenState extends State<WelcomeScreen> {
  final _pageController = PageController();
  int _currentPage = 0;

  static const _pageCount = 4;

  @override
  void dispose() {
    _pageController.dispose();
    super.dispose();
  }

  void _markSeen() {
    unawaited(
      sl<SharedPreferences>().setBool(StorageKeys.hasSeenWelcome, true),
    );
  }

  void _skip() {
    _markSeen();
    context.go(Routes.login);
  }

  void _getStarted() {
    _markSeen();
    context.go(Routes.signup);
  }

  void _next() {
    if (_currentPage == _pageCount - 1) {
      _getStarted();
      return;
    }
    _pageController.nextPage(
      duration: const Duration(milliseconds: 300),
      curve: Curves.easeOut,
    );
  }

  void _back() {
    _pageController.previousPage(
      duration: const Duration(milliseconds: 300),
      curve: Curves.easeOut,
    );
  }

  @override
  Widget build(BuildContext context) {
    final isLast = _currentPage == _pageCount - 1;

    return AppScaffold(
      body: Column(
        children: [
          AppSpacing.verticalSm,
          SizedBox(
            height: 48.h,
            child: Row(
              children: [
                if (_currentPage > 0)
                  IconButton(
                    icon: const Icon(Icons.arrow_back),
                    color: context.colorScheme.onSurface,
                    onPressed: _back,
                  ),
                const Spacer(),
                TextButton(onPressed: _skip, child: const Text('Skip')),
              ],
            ),
          ),
          Expanded(
            child: PageView(
              controller: _pageController,
              onPageChanged: (i) => setState(() => _currentPage = i),
              children: const [
                HookPage(),
                CurrencyShowcase(),
                PreviewDashboard(),
                TrustPage(),
              ],
            ),
          ),
        ],
      ),
      bottomNavigationBar: OnboardingBottomBar(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            WelcomeDots(current: _currentPage, total: _pageCount),
            AppSpacing.verticalLg,
            SizedBox(
              width: double.infinity,
              child: AppButton(
                onPressed: _next,
                label: isLast ? 'Get started' : 'Next',
              ),
            ),
            AppSpacing.verticalLg,
            AuthNavLink(
              promptText: 'Already have an account? ',
              actionText: 'Log in',
              onTap: _skip,
            ),
          ],
        ),
      ),
    );
  }
}
