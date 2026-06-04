import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:purchases_flutter/purchases_flutter.dart';
import 'package:raydar_mobile/core/billing/billing_repository.dart';
import 'package:raydar_mobile/core/billing/billing_service.dart';
import 'package:raydar_mobile/core/billing/entitlement_state.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';

/// App-level single source of truth for Plus entitlement. Reads server truth
/// from [BillingRepository] and re-fetches whenever RevenueCat reports a
/// CustomerInfo change (purchase, renewal, background update) — the RC event is
/// only a trigger, never the gate. Read by the Settings entry, the paywall, and
/// future feature gating.
class EntitlementCubit extends Cubit<EntitlementState> {
  EntitlementCubit({
    required BillingRepository repository,
    required BillingService billing,
  }) : _repository = repository,
       _billing = billing,
       super(const EntitlementState()) {
    _billing.addCustomerInfoUpdateListener(_onCustomerInfo);
  }

  final BillingRepository _repository;
  final BillingService _billing;

  // Coalesces overlapping refreshes (auth bootstrap + RC listener can both fire)
  // so a slow fetch can't emit on top of a newer one.
  Future<void>? _inFlight;

  void _onCustomerInfo(CustomerInfo _) => refresh();

  /// Fetches the latest server-truth entitlement. Keeps the last known value on
  /// failure (transient network / unauthenticated) so the UI never flickers to
  /// free on a blip. Concurrent calls share one in-flight fetch.
  Future<void> refresh() {
    if (isClosed) return Future<void>.value();
    return _inFlight ??= _doRefresh().whenComplete(() => _inFlight = null);
  }

  Future<void> _doRefresh() async {
    try {
      final entitlement = await _repository.fetchEntitlement();
      if (isClosed) return;
      emit(EntitlementState(entitlement: entitlement));
    } on ApiException catch (e) {
      AppLogger.warning('Entitlement refresh failed: ${e.message}');
    }
  }

  /// Clears entitlement on sign-out.
  void clear() => emit(const EntitlementState());

  @override
  Future<void> close() {
    _billing.removeCustomerInfoUpdateListener(_onCustomerInfo);
    return super.close();
  }
}
