import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/notifications/notifications.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

/// Passive recovery path for users who declined notifications earlier.
/// Only surfaces when there's real activity to justify it (a pending
/// review), the OS permission is off, and the reminder cadence allows it —
/// see [NotificationReminderStore] for the dismiss/snooze rules.
class NotificationReminderBanner extends StatefulWidget {
  const NotificationReminderBanner({required this.reviewCount, super.key});

  final int reviewCount;

  @override
  State<NotificationReminderBanner> createState() =>
      _NotificationReminderBannerState();
}

class _NotificationReminderBannerState
    extends State<NotificationReminderBanner> {
  bool _visible = false;

  @override
  void initState() {
    super.initState();
    _resolveVisibility();
  }

  @override
  void didUpdateWidget(covariant NotificationReminderBanner oldWidget) {
    super.didUpdateWidget(oldWidget);
    // The widget instance persists across dashboard rebuilds (pull-to-refresh,
    // etc.) even when reviewCount doesn't change, so re-check every time —
    // otherwise a permission grant made outside the app (OS Settings) or a
    // snooze expiring mid-session never gets picked back up.
    _resolveVisibility();
  }

  Future<void> _resolveVisibility() async {
    if (widget.reviewCount <= 0) return;

    final status = await sl<NotificationService>().authorizationStatus();
    final osAuthorized =
        status == AuthorizationStatus.authorized ||
        status == AuthorizationStatus.provisional;
    if (osAuthorized) {
      if (mounted) setState(() => _visible = false);
      return;
    }

    final shouldShow = await sl<NotificationReminderStore>().shouldShow();
    if (mounted) setState(() => _visible = shouldShow);
  }

  Future<void> _turnOn() async {
    await ensureNotificationPermission(context);
    // Re-check the OS status instead of assuming success — the user may
    // have declined the dialog or the native prompt, in which case the
    // banner should stay up rather than silently vanish.
    if (mounted) await _resolveVisibility();
  }

  Future<void> _dismiss() async {
    await sl<NotificationReminderStore>().dismiss();
    if (mounted) setState(() => _visible = false);
  }

  @override
  Widget build(BuildContext context) {
    if (!_visible) return const SizedBox.shrink();

    return Padding(
      padding: EdgeInsets.only(
        left: AppSpacing.xl.w,
        right: AppSpacing.xl.w,
        bottom: AppSpacing.lg.h,
      ),
      child: ActionBanner(
        message:
            'A transaction needs your review. Turn on alerts to catch '
            'these in real time.',
        actionLabel: 'Turn on',
        icon: Icons.notifications_none,
        onAction: _turnOn,
        onDismiss: _dismiss,
      ),
    );
  }
}
