import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:go_router/go_router.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/routing/routes.dart';
import 'package:raydar_mobile/core/theme/app_spacing.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

/// Shared chrome for the submit-a-bank steps: a borderless app bar, the
/// standard step scaffold (app bar + scrollable body + sticky footer), and a
/// few small presentation helpers reused across the step widgets.

PreferredSizeWidget submitAppBar(
  BuildContext context, {
  String title = '',
  VoidCallback? onBack,
}) {
  return AppBar(
    automaticallyImplyLeading: false,
    centerTitle: true,
    title: title.isEmpty ? null : Text(title),
    leading: onBack == null
        ? null
        : IconButton(icon: const Icon(Icons.arrow_back), onPressed: onBack),
  );
}

EdgeInsets submitPad(BuildContext context) => EdgeInsets.fromLTRB(
  AppSpacing.xl.w,
  AppSpacing.sm.h,
  AppSpacing.xl.w,
  AppSpacing.xl.h,
);

/// 56×56 rounded icon tile used at the top of gate/opt-in.
Widget submitIconTile(BuildContext context, IconData icon) {
  final colors = context.colorScheme;
  return Container(
    width: 56.r,
    height: 56.r,
    decoration: BoxDecoration(
      color: colors.surfaceContainerHigh,
      borderRadius: BorderRadius.circular(15),
    ),
    alignment: Alignment.center,
    child: Icon(icon, size: 26.r, color: colors.primary),
  );
}

Text submitHeading(BuildContext context, String text) => Text(
  text,
  style: context.textTheme.headlineSmall?.copyWith(
    color: context.colorScheme.primary,
    fontWeight: FontWeight.w700,
    height: 1.15,
  ),
);

Text submitIntro(BuildContext context, String text) => Text(
  text,
  style: context.textTheme.bodyMedium?.copyWith(
    color: context.colorScheme.onSurfaceVariant,
    height: 1.5,
  ),
);

/// End the flow on My Submissions without stacking a duplicate: if the list is
/// already in the stack (we opened the flow from it), pop back to it; otherwise
/// replace the finished flow with it so Back doesn't re-enter the flow.
void goToMySubmissions(BuildContext context) {
  final listInStack = GoRouter.of(context)
      .routerDelegate
      .currentConfiguration
      .routes
      .whereType<GoRoute>()
      .any((r) => r.path == Routes.mySubmissions);
  if (listInStack) {
    Navigator.of(
      context,
      rootNavigator: true,
    ).popUntil((route) => route.settings.name == Routes.mySubmissions);
  } else {
    context.pushReplacement(Routes.mySubmissions);
  }
}

/// Standard step layout: app bar + scrollable body + sticky footer.
class SubmitStepScaffold extends StatelessWidget {
  const SubmitStepScaffold({
    required this.body,
    this.title = '',
    this.onBack,
    this.footer = const [],
    super.key,
  });

  final Widget body;
  final String title;
  final VoidCallback? onBack;
  final List<Widget> footer;

  @override
  Widget build(BuildContext context) {
    return AppScaffold(
      appBar: submitAppBar(context, title: title, onBack: onBack),
      body: Column(
        children: [
          Expanded(child: SingleChildScrollView(child: body)),
          if (footer.isNotEmpty) _Footer(children: footer),
        ],
      ),
    );
  }
}

/// Sticky bottom action area: full-width buttons stacked with small gaps.
class _Footer extends StatelessWidget {
  const _Footer({required this.children});
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    return Container(
      color: context.colorScheme.surfaceContainerLowest,
      padding: EdgeInsets.fromLTRB(
        AppSpacing.xl.w,
        AppSpacing.md.h,
        AppSpacing.xl.w,
        AppSpacing.xl.h,
      ),
      child: SafeArea(
        top: false,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            for (var i = 0; i < children.length; i++) ...[
              if (i > 0) AppSpacing.verticalSm,
              SizedBox(width: double.infinity, child: children[i]),
            ],
          ],
        ),
      ),
    );
  }
}
