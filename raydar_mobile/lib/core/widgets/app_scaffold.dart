import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

/// Configurable scaffold wrapper.
///
/// Provides a single place to attach global listeners (snackbar messages,
/// toasts, connectivity banners, etc.) while letting each screen opt-in to
/// only the chrome it needs (AppBar, FAB, bottom nav, …).
class AppScaffold extends StatelessWidget {
  const AppScaffold({
    required this.body,
    this.title,
    this.showBackButton = false,
    this.actions,
    this.appBar,
    this.floatingActionButton,
    this.bottomNavigationBar,
    super.key,
  });

  /// The main content of the screen.
  final Widget body;

  /// If provided, an [AppBar] is shown with this title.
  final String? title;

  /// When `true`, a leading back-arrow that calls [context.pop] is shown.
  final bool showBackButton;

  /// Trailing actions for the auto-built AppBar.
  final List<Widget>? actions;

  /// A fully custom AppBar — overrides [title], [showBackButton], and
  /// [actions] when provided.
  final PreferredSizeWidget? appBar;

  /// Optional floating action button.
  final Widget? floatingActionButton;

  /// Optional bottom navigation bar — opt-in, not shown by default.
  final Widget? bottomNavigationBar;

  PreferredSizeWidget? _buildAppBar(BuildContext context) {
    if (appBar != null) return appBar;

    final hasAppBarContent = title != null || showBackButton || actions != null;
    if (!hasAppBarContent) return null;

    return AppBar(
      automaticallyImplyLeading: false,
      centerTitle: true,
      titleTextStyle: Theme.of(context).textTheme.titleMedium,
      leading: showBackButton
          ? IconButton(
              icon: const Icon(Icons.arrow_back),
              onPressed: () => context.pop(),
            )
          : null,
      title: title != null ? Text(title!) : null,
      actions: actions,
    );
  }

  @override
  Widget build(BuildContext context) {
    // Add global listeners here (e.g. BlocListener for snackbar messages).

    final resolvedAppBar = _buildAppBar(context);
    final resolvedBody = resolvedAppBar == null
        ? SafeArea(bottom: false, child: body)
        : body;

    return GestureDetector(
      onTap: () => FocusScope.of(context).unfocus(),
      child: Scaffold(
        appBar: resolvedAppBar,
        body: resolvedBody,
        floatingActionButton: floatingActionButton,
        bottomNavigationBar: bottomNavigationBar,
      ),
    );
  }
}
