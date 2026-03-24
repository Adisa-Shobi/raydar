import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/email_provider.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:skeletonizer/skeletonizer.dart';

class ConnectedAccountsList extends StatelessWidget {
  const ConnectedAccountsList({
    required this.providers,
    required this.connectedProviders,
    required this.onConnect,
    this.connectingProvider,
    this.isLoading = false,
    this.isLoadingProviders = false,
    super.key,
  });

  final List<EmailProvider> providers;
  final Set<String> connectedProviders;
  final ValueChanged<String> onConnect;
  final String? connectingProvider;
  final bool isLoading;
  final bool isLoadingProviders;

  static const _fakePlaceholders = [
    EmailProvider(
      code: '',
      name: 'Provider Name',
      logoUrl: '',
      available: false,
    ),
    EmailProvider(
      code: '',
      name: 'Provider Name',
      logoUrl: '',
      available: false,
    ),
  ];

  @override
  Widget build(BuildContext context) {
    final items = isLoadingProviders ? _fakePlaceholders : providers;

    return Skeletonizer(
      enabled: isLoadingProviders,
      child: Column(
        children: [
          for (int i = 0; i < items.length; i++) ...[
            if (i > 0) AppSpacing.verticalMd,
            _buildCard(items[i]),
          ],
        ],
      ),
    );
  }

  Widget _buildCard(EmailProvider provider) {
    final isConnected = connectedProviders.contains(provider.oauthProvider);
    final isThisLoading = isLoading && connectingProvider == provider.code;

    final Widget action;
    if (!provider.available) {
      action = const _ComingSoonBadge();
    } else if (isConnected) {
      action = _DisconnectAction(onPressed: () {});
    } else {
      action = _ConnectAction(
        onPressed: isLoading ? null : () => onConnect(provider.code),
        isLoading: isThisLoading,
      );
    }

    return _ProviderCard(
      icon: _ProviderIcon(url: provider.logoUrl),
      name: provider.name,
      isConnected: isConnected,
      action: action,
    );
  }
}

class _ProviderIcon extends StatelessWidget {
  const _ProviderIcon({required this.url});

  final String url;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: 40.r,
      height: 40.r,
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerLowest,
        shape: BoxShape.circle,
        border: Border.all(
          color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
        ),
      ),
      child: ClipOval(
        child: Padding(
          padding: EdgeInsets.all(8.r),
          child: Image.network(
            url,
            fit: BoxFit.contain,
            errorBuilder: (_, _, _) => Icon(
              Icons.mail_outline,
              size: 20.r,
              color: context.colorScheme.onSurfaceVariant,
            ),
          ),
        ),
      ),
    );
  }
}

class _ProviderCard extends StatelessWidget {
  const _ProviderCard({
    required this.icon,
    required this.name,
    required this.isConnected,
    required this.action,
  });

  final Widget icon;
  final String name;
  final bool isConnected;
  final Widget action;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.lg.w,
        vertical: AppSpacing.md.h,
      ),
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(
          color: context.colorScheme.outlineVariant.withValues(alpha: 0.15),
        ),
      ),
      child: Row(
        children: [
          icon,
          SizedBox(width: AppSpacing.md.w),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  name,
                  style: context.textTheme.bodyMedium?.copyWith(
                    color: context.colorScheme.onSurface,
                  ),
                ),
                SizedBox(height: 2.h),
                Row(
                  children: [
                    Container(
                      width: 6.r,
                      height: 6.r,
                      decoration: BoxDecoration(
                        shape: BoxShape.circle,
                        color: isConnected
                            ? const Color(0xFF34C759)
                            : context.colorScheme.onSurfaceVariant,
                      ),
                    ),
                    SizedBox(width: AppSpacing.xs.w),
                    Text(
                      isConnected ? 'Connected' : 'Not connected',
                      style: context.textTheme.labelSmall?.copyWith(
                        color: isConnected
                            ? const Color(0xFF34C759)
                            : context.colorScheme.onSurfaceVariant,
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
          action,
        ],
      ),
    );
  }
}

class _ConnectAction extends StatelessWidget {
  const _ConnectAction({required this.onPressed, this.isLoading = false});

  final VoidCallback? onPressed;
  final bool isLoading;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      height: 36.h,
      child: FilledButton(
        onPressed: isLoading ? null : onPressed,
        style: FilledButton.styleFrom(
          padding: EdgeInsets.symmetric(horizontal: AppSpacing.lg.w),
        ),
        child: isLoading
            ? SizedBox(
                width: 16.r,
                height: 16.r,
                child: const CircularProgressIndicator(strokeWidth: 2),
              )
            : const Text('Connect'),
      ),
    );
  }
}

class _DisconnectAction extends StatelessWidget {
  const _DisconnectAction({required this.onPressed});

  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    return TextButton(
      onPressed: onPressed,
      child: Text(
        'DISCONNECT',
        style: context.textTheme.labelSmall?.copyWith(
          color: context.colorScheme.onSurfaceVariant,
          fontWeight: FontWeight.w500,
          letterSpacing: 0.5,
        ),
      ),
    );
  }
}

class _ComingSoonBadge extends StatelessWidget {
  const _ComingSoonBadge();

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: EdgeInsets.symmetric(horizontal: AppSpacing.sm.w, vertical: 4.h),
      decoration: BoxDecoration(
        color: context.colorScheme.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(AppSpacing.xs),
      ),
      child: Text(
        'COMING SOON',
        style: context.textTheme.labelSmall?.copyWith(
          color: context.colorScheme.onSurfaceVariant,
          fontWeight: FontWeight.w500,
          letterSpacing: 0.5,
          fontSize: 10.sp,
        ),
      ),
    );
  }
}
