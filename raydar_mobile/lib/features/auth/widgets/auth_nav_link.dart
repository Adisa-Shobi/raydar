import 'package:flutter/material.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/theme/app_colors.dart';

class AuthNavLink extends StatelessWidget {
  const AuthNavLink({
    required this.promptText,
    required this.actionText,
    required this.onTap,
    super.key,
  });

  final String promptText;
  final String actionText;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Wrap(
      alignment: WrapAlignment.center,
      children: [
        Text(promptText, style: context.textTheme.bodySmall),
        GestureDetector(
          onTap: onTap,
          child: Text(
            actionText,
            style: context.textTheme.bodySmall?.copyWith(
              color: AppColors.accentBlue,
              fontWeight: FontWeight.w600,
            ),
          ),
        ),
      ],
    );
  }
}
