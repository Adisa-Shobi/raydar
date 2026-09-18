import 'dart:io';

import 'package:raydar_mobile/core/config/app_config.dart';
import 'package:url_launcher/url_launcher.dart';

/// Whether to offer the "Log spend with Siri" shortcut.
///
/// The App Intent behind it is `@available(iOS 16.0, *)` while the deployment
/// target is 15.0, and the download link is an iCloud page that does nothing
/// on Android — so both entry points hide rather than fail after the tap. An
/// unset LOG_SPEND_SHORTCUT_URL hides them too: opening the bare Shortcuts app
/// is a dead end that reads as a bug rather than as the misconfiguration it is.
bool get supportsSiriShortcut {
  if (!Platform.isIOS || AppConfig.logSpendShortcut.isEmpty) return false;
  final major = RegExp(r'\d+').firstMatch(Platform.operatingSystemVersion);
  // The version string's format isn't contractual; an unreadable one on iOS
  // means a modern device far more often than not.
  if (major == null) return true;
  return (int.tryParse(major.group(0)!) ?? 16) >= 16;
}

/// Opens [url] in the system browser/app, silently no-op'ing on a malformed
/// URL rather than throwing — matches the pattern already used for the
/// privacy/terms/support links.
Future<void> launchAppLink(String url) async {
  final uri = Uri.tryParse(url);
  if (uri == null || !uri.hasScheme) return;
  await launchUrl(uri, mode: LaunchMode.externalApplication);
}
