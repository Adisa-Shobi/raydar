import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/config/app_config.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:url_launcher/url_launcher.dart';

/// Required auto-renew disclosure + Terms / Privacy links. Store name keys off
/// the platform; links hide when their URL is unset (dev builds).
class PaywallFinePrint extends StatelessWidget {
  const PaywallFinePrint({required this.thenLabel, super.key});

  /// e.g. "then $29.00/yr" — what the user is charged after the trial.
  final String thenLabel;

  @override
  Widget build(BuildContext context) {
    final colors = context.colorScheme;
    final store = Platform.isIOS ? 'App Store' : 'Play Store';
    final hasTerms = AppConfig.termsUrl.isNotEmpty;
    final hasPrivacy = AppConfig.privacyUrl.isNotEmpty;
    final caption = context.textTheme.labelSmall?.copyWith(
      color: colors.onSurfaceVariant,
      height: 1.5,
    );

    return Column(
      children: [
        Text(
          '$thenLabel · cancel anytime. Auto-renews until cancelled in '
          '$store settings.',
          textAlign: TextAlign.center,
          style: caption,
        ),
        if (hasTerms || hasPrivacy) ...[
          SizedBox(height: AppSpacing.xs.h),
          Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              if (hasTerms) _LegalLink(label: 'Terms', url: AppConfig.termsUrl),
              if (hasTerms && hasPrivacy) Text('  ·  ', style: caption),
              if (hasPrivacy)
                _LegalLink(label: 'Privacy', url: AppConfig.privacyUrl),
            ],
          ),
        ],
      ],
    );
  }
}

class _LegalLink extends StatelessWidget {
  const _LegalLink({required this.label, required this.url});

  final String label;
  final String url;

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: () {
        final uri = Uri.tryParse(url);
        if (uri != null && uri.hasScheme) {
          launchUrl(uri, mode: LaunchMode.externalApplication);
        }
      },
      child: Text(
        label,
        style: context.textTheme.labelSmall?.copyWith(
          color: AppColors.accentBlue,
        ),
      ),
    );
  }
}
