import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_state.dart' as lock;

class SplashScreen extends StatelessWidget {
  const SplashScreen({super.key});

  @override
  Widget build(BuildContext context) => const _SplashView();
}

class _SplashView extends StatefulWidget {
  const _SplashView();

  @override
  State<_SplashView> createState() => _SplashViewState();
}

class _SplashViewState extends State<_SplashView>
    with SingleTickerProviderStateMixin {
  static const Duration _animationDuration = Duration(milliseconds: 820);
  static const Duration _minimumHold = Duration(milliseconds: 1200);
  static const Duration _maxWait = Duration(seconds: 5);
  static const Curve _easeOut = Cubic(0.16, 1, 0.3, 1);

  late final AnimationController _controller;
  late final Animation<double> _logoOpacity;
  late final Animation<double> _logoScale;
  late final Animation<double> _brandOpacity;
  late final Animation<double> _brandTranslate;

  Timer? _minimumHoldTimer;
  Timer? _maxWaitTimer;
  bool _minimumElapsed = false;
  bool _exited = false;

  @override
  void initState() {
    super.initState();

    _controller = AnimationController(
      vsync: this,
      duration: _animationDuration,
    );

    final logoCurve = CurvedAnimation(
      parent: _controller,
      curve: const Interval(0.0, 0.854, curve: _easeOut),
    );
    _logoOpacity = Tween<double>(begin: 0, end: 1).animate(logoCurve);
    _logoScale = Tween<double>(begin: 0.94, end: 1).animate(logoCurve);

    final brandCurve = CurvedAnimation(
      parent: _controller,
      curve: const Interval(0.146, 1.0, curve: _easeOut),
    );
    _brandOpacity = Tween<double>(begin: 0, end: 1).animate(brandCurve);
    _brandTranslate = Tween<double>(begin: 8, end: 0).animate(brandCurve);

    _controller.forward();

    _minimumHoldTimer = Timer(_minimumHold, () {
      if (!mounted) return;
      _minimumElapsed = true;
      _maybeExit();
    });

    // Defense: if auth never resolves (storage hang, throw), exit anyway.
    _maxWaitTimer = Timer(
      _maxWait,
      () => _forceExit(AuthStatus.unauthenticated),
    );
  }

  @override
  void dispose() {
    _minimumHoldTimer?.cancel();
    _maxWaitTimer?.cancel();
    _controller.dispose();
    super.dispose();
  }

  void _maybeExit() {
    if (!_minimumElapsed || _exited || !mounted) return;
    final authStatus = context.read<AuthCubit>().state.status;
    final lockReady = context.read<LockCubit>().state.isReady;
    if (authStatus == AuthStatus.unknown) return;
    if (!lockReady) return;
    _forceExit(authStatus);
  }

  void _forceExit(AuthStatus status) {
    if (_exited || !mounted) return;
    _exited = true;
    final destination = status == AuthStatus.authenticated
        ? Routes.home
        : Routes.login;
    context.go(destination);
  }

  @override
  Widget build(BuildContext context) {
    return MultiBlocListener(
      listeners: [
        BlocListener<AuthCubit, AuthState>(
          listenWhen: (prev, curr) => prev.status != curr.status,
          listener: (context, _) => _maybeExit(),
        ),
        BlocListener<LockCubit, lock.LockState>(
          listenWhen: (prev, curr) => prev.isReady != curr.isReady,
          listener: (context, _) => _maybeExit(),
        ),
      ],
      child: PopScope(
        canPop: false,
        child: Scaffold(
          backgroundColor: context.colorScheme.surfaceContainerLowest,
          body: Stack(
            children: [
              Center(child: _buildLogo()),
              // Bottom offset matches the native splash storyboard (56pt fixed,
              // not ScreenUtil-scaled) so the brand lockup doesn't shift at handoff.
              Positioned(
                left: 0,
                right: 0,
                bottom: 56,
                child: _buildBrandLockup(context),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildLogo() {
    return AnimatedBuilder(
      animation: _controller,
      builder: (context, _) {
        return Opacity(
          opacity: _logoOpacity.value,
          child: Transform.scale(
            scale: _logoScale.value,
            child: Image.asset(
              'assets/images/logo.png',
              width: 88.r,
              height: 88.r,
            ),
          ),
        );
      },
    );
  }

  Widget _buildBrandLockup(BuildContext context) {
    return AnimatedBuilder(
      animation: _controller,
      builder: (context, _) {
        return Opacity(
          opacity: _brandOpacity.value,
          child: Transform.translate(
            offset: Offset(0, _brandTranslate.value),
            child: Column(
              children: [
                Text(
                  'Raydar',
                  style: context.textTheme.titleLarge?.copyWith(
                    fontSize: 22.sp,
                    fontWeight: FontWeight.w700,
                    letterSpacing: -0.44,
                    height: 1.0,
                    color: context.colorScheme.primary,
                  ),
                ),
                SizedBox(height: 6.h),
                Text(
                  'Reclaim Your Finances'.toUpperCase(),
                  style: context.textTheme.labelSmall?.copyWith(
                    fontSize: 11.sp,
                    fontWeight: FontWeight.w400,
                    letterSpacing: 2.0,
                    color: context.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}
