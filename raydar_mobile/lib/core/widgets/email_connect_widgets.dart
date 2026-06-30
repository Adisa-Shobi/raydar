import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';

class ConnectionCheckingIndicator extends StatelessWidget {
  const ConnectionCheckingIndicator({super.key});

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        SizedBox(
          width: 16.r,
          height: 16.r,
          child: const CircularProgressIndicator(strokeWidth: 2),
        ),
        AppSpacing.horizontalSm,
        Text(
          'Checking connection status...',
          style: context.textTheme.bodySmall?.copyWith(
            color: context.colorScheme.onSurfaceVariant,
          ),
        ),
      ],
    );
  }
}

class OAuthSecureFooter extends StatelessWidget {
  const OAuthSecureFooter({super.key});

  @override
  Widget build(BuildContext context) {
    return Text(
      'Your credentials are never stored.\n'
      'We use secure OAuth2 for all connections.',
      style: context.textTheme.labelSmall?.copyWith(
        color: context.colorScheme.onSurfaceVariant,
      ),
      textAlign: TextAlign.center,
    );
  }
}
