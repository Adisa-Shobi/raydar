import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/config/app_config.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:url_launcher/url_launcher.dart';

class AuthFooter extends StatefulWidget {
  const AuthFooter({super.key});

  @override
  State<AuthFooter> createState() => _AuthFooterState();
}

class _AuthFooterState extends State<AuthFooter> {
  late final TapGestureRecognizer _privacyRecognizer;
  late final TapGestureRecognizer _termsRecognizer;
  late final TapGestureRecognizer _supportRecognizer;

  @override
  void initState() {
    super.initState();
    _privacyRecognizer = TapGestureRecognizer()
      ..onTap = () => _launch(AppConfig.privacyUrl);
    _termsRecognizer = TapGestureRecognizer()
      ..onTap = () => _launch(AppConfig.termsUrl);
    _supportRecognizer = TapGestureRecognizer()
      ..onTap = () => _launch(AppConfig.supportUrl);
  }

  @override
  void dispose() {
    _privacyRecognizer.dispose();
    _termsRecognizer.dispose();
    _supportRecognizer.dispose();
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
    final muted = context.colorScheme.onSurfaceVariant;
    final style = context.textTheme.labelSmall?.copyWith(color: muted);

    return Padding(
      padding: EdgeInsets.only(top: AppSpacing.xl.h, bottom: AppSpacing.lg.h),
      child: Text.rich(
        TextSpan(
          style: style,
          children: [
            TextSpan(text: 'Privacy', recognizer: _privacyRecognizer),
            const TextSpan(text: '  •  '),
            TextSpan(text: 'Terms', recognizer: _termsRecognizer),
            const TextSpan(text: '  •  '),
            TextSpan(text: 'Support', recognizer: _supportRecognizer),
          ],
        ),
        textAlign: TextAlign.center,
      ),
    );
  }
}
