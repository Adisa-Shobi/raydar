import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/models/connected_provider.dart';
import 'package:raydar_mobile/core/models/email_provider.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/app_button.dart';
import 'package:raydar_mobile/core/widgets/app_network_image.dart';
import 'package:raydar_mobile/core/widgets/connect_primer_sheet.dart';
import 'package:skeletonizer/skeletonizer.dart';

class ConnectedAccountsList extends StatelessWidget {
  const ConnectedAccountsList({
    required this.providers,
    required this.connectedProviders,
    required this.onConnect,
    this.onDisconnect,
    this.connectingProvider,
    this.disconnectingProvider,
    this.isLoading = false,
    this.isLoadingProviders = false,
    super.key,
  });

  final List<EmailProvider> providers;
  final List<ConnectedProvider> connectedProviders;
  final ValueChanged<String> onConnect;
  final ValueChanged<String>? onDisconnect;
  final String? connectingProvider;
  final String? disconnectingProvider;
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
            _buildCard(context, items[i]),
          ],
        ],
      ),
    );
  }

  Widget _buildCard(BuildContext context, EmailProvider provider) {
    final connected = connectedProviders
        .where((c) => c.provider == (provider.oauthProvider ?? provider.code))
        .firstOrNull;
    final isConnected = connected != null;
    final isThisLoading = isLoading && connectingProvider == provider.code;
    final isThisDisconnecting = disconnectingProvider == provider.code;

    final Widget action;
    if (!provider.available) {
      action = const _ComingSoonBadge();
    } else if (isConnected) {
      action = AppButton(
        label: 'Disconnect',
        variant: AppButtonVariant.outlined,
        onPressed: onDisconnect != null && !isThisDisconnecting
            ? () => onDisconnect!(provider.code)
            : null,
        isLoading: isThisDisconnecting,
      );
    } else {
      action = AppButton(
        label: 'Connect',
        variant: AppButtonVariant.filled,
        onPressed: isLoading
            ? null
            : () async {
                final proceed = await maybeShowConnectPrimer(context, provider);
                if (proceed && context.mounted) onConnect(provider.code);
              },
        isLoading: isThisLoading,
      );
    }

    return _ProviderCard(
      icon: _ProviderIcon(url: provider.logoUrl),
      name: provider.name,
      isConnected: isConnected,
      connectedEmail: connected?.email,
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
          padding: EdgeInsets.all(AppSpacing.sm.r),
          child: AppNetworkImage(
            imageUrl: url,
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
    this.connectedEmail,
  });

  final Widget icon;
  final String name;
  final bool isConnected;
  final String? connectedEmail;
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
          AppSpacing.horizontalMd,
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
                AppSpacing.verticalXs,
                Row(
                  children: [
                    Container(
                      width: 6.r,
                      height: 6.r,
                      decoration: BoxDecoration(
                        shape: BoxShape.circle,
                        color: isConnected
                            ? context.colorScheme.tertiary
                            : context.colorScheme.onSurfaceVariant,
                      ),
                    ),
                    AppSpacing.horizontalXs,
                    Text(
                      isConnected ? 'Connected' : 'Not connected',
                      style: context.textTheme.labelSmall?.copyWith(
                        color: isConnected
                            ? context.colorScheme.tertiary
                            : context.colorScheme.onSurfaceVariant,
                      ),
                    ),
                  ],
                ),
                if (connectedEmail != null) ...[
                  AppSpacing.verticalXs,
                  Text(
                    connectedEmail!,
                    style: context.textTheme.labelSmall?.copyWith(
                      color: context.colorScheme.onSurfaceVariant.withValues(
                        alpha: 0.6,
                      ),
                    ),
                    overflow: TextOverflow.ellipsis,
                  ),
                ],
              ],
            ),
          ),
          AppSpacing.horizontalMd,
          action,
        ],
      ),
    );
  }
}

class _ComingSoonBadge extends StatelessWidget {
  const _ComingSoonBadge();

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: AppSpacing.sm.w,
        vertical: AppSpacing.xs.h,
      ),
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
