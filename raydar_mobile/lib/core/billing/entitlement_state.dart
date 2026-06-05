import 'package:raydar_mobile/core/billing/plus_entitlement.dart';

/// App-wide Plus entitlement state. Server truth (`GET /billing/entitlements`)
/// is the only signal; RevenueCat's local CustomerInfo is never read here.
class EntitlementState {
  const EntitlementState({this.entitlement});

  final PlusEntitlement? entitlement;

  bool get hasPlus => entitlement?.hasPlus ?? false;
}
