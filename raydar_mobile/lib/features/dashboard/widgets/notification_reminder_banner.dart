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

  Future<void> _resolveVisibility() async {
    if (widget.reviewCount <= 0) return;

    final status = await sl<NotificationService>().authorizationStatus();
    final osAuthorized =
        status == AuthorizationStatus.authorized ||
        status == AuthorizationStatus.provisional;
    if (osAuthorized) return;

    final shouldShow = await sl<NotificationReminderStore>().shouldShow();
    if (shouldShow && mounted) setState(() => _visible = true);
  }

  Future<void> _turnOn() async {
    await ensureNotificationPermission(context);
    if (mounted) setState(() => _visible = false);
  }

  Future<void> _dismiss() async {
    await sl<NotificationReminderStore>().dismiss();
    if (mounted) setState(() => _visible = false);
  }

  @override
  Widget build(BuildContext context) {
    if (!_visible) return const SizedBox.shrink();

    return Padding(
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.xl.w),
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
