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

  // Bumped by [clear] at each session boundary. This cubit is an app-lifetime
  // singleton (never closed on logout), so a refresh started for the previous
  // user must not emit into — or be coalesced onto by — a new session.
  int _session = 0;

  void _onCustomerInfo(CustomerInfo _) => refresh();

  /// Fetches the latest server-truth entitlement. Keeps the last known value on
  /// failure (transient network / unauthenticated) so the UI never flickers to
  /// free on a blip. Concurrent calls in the same session share one in-flight
  /// fetch; a fetch from a prior session is discarded, never reused.
  Future<void> refresh() {
    if (isClosed) return Future<void>.value();
    final inFlight = _inFlight;
    if (inFlight != null) return inFlight;
    final session = _session;
    final future = _doRefresh(session).whenComplete(() {
      // Don't clobber a newer session's in-flight fetch.
      if (_session == session) _inFlight = null;
    });
    return _inFlight = future;
  }

  Future<void> _doRefresh(int session) async {
    try {
      final entitlement = await _repository.fetchEntitlement();
      if (isClosed || session != _session) return;
      emit(EntitlementState(entitlement: entitlement));
    } on NotFoundException {
      // Plus gate is off (server 404) — definitive free, not a transient blip.
      if (isClosed || session != _session) return;
      emit(const EntitlementState());
    } on ApiException catch (e) {
      // Transient — keep the last known value.
      AppLogger.warning('Entitlement refresh failed: ${e.message}');
    }
  }

  /// Clears entitlement on sign-out and invalidates any in-flight refresh from
  /// the ending session so its result can't re-emit or be coalesced onto.
  void clear() {
    _session++;
    _inFlight = null;
    emit(const EntitlementState());
  }

  @override
  Future<void> close() {
    _billing.removeCustomerInfoUpdateListener(_onCustomerInfo);
    return super.close();
  }
}
