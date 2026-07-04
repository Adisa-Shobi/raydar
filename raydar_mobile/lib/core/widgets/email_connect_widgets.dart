import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';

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
