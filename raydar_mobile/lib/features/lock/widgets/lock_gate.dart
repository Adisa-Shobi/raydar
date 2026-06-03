import 'package:flutter/material.dart';
import 'package:flutter_app_lock/flutter_app_lock.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_state.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_state.dart' as lock;

/// Bridges [AuthCubit] + [LockCubit] to `flutter_app_lock`:
/// - cold start with an existing PIN → show the lock once,
/// - a PIN set later this session (setup) → enable re-lock without showing now,
/// - logout / PIN cleared → disable so the login screen isn't covered.
///
/// Lives inside `AppLock`'s builder subtree so `AppLock.of(context)` resolves.
class LockGate extends StatefulWidget {
  const LockGate({required this.child, super.key});

  final Widget child;

  @override
  State<LockGate> createState() => _LockGateState();
}

class _LockGateState extends State<LockGate> {
  bool _coldStartHandled = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _sync());
  }

  void _sync() {
    if (!mounted) return;
    final authStatus = context.read<AuthCubit>().state.status;
    final lock = context.read<LockCubit>().state;
    // Wait until both auth and lock state have resolved so the cold-start
    // decision is made against final values, not defaults.
    if (authStatus == AuthStatus.unknown || !lock.isReady) return;

    final shouldLock = authStatus == AuthStatus.authenticated && lock.hasPin;
    final appLock = AppLock.of(context);
    if (appLock == null) return;

    if (!_coldStartHandled) {
      _coldStartHandled = true;
      appLock.setEnabled(shouldLock);
      if (shouldLock) appLock.showLockScreen();
      return;
    }
    // After cold start, keep enablement in sync but never auto-show: a PIN set
    // this session (or a fresh login) leaves the user already inside.
    appLock.setEnabled(shouldLock);
  }

  @override
  Widget build(BuildContext context) {
    return MultiBlocListener(
      listeners: [
        BlocListener<AuthCubit, AuthState>(
          listenWhen: (p, c) => p.status != c.status,
          listener: (_, _) => _sync(),
        ),
        BlocListener<LockCubit, lock.LockState>(
          listenWhen: (p, c) => p.isReady != c.isReady || p.hasPin != c.hasPin,
          listener: (_, _) => _sync(),
        ),
      ],
      child: widget.child,
    );
  }
}
