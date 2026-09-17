import 'package:decimal/decimal.dart';
import 'package:flutter/services.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';

const _pendingQueueChannel = MethodChannel('com.raydar.pendingQueue');

/// Queued entries carry no user identity, so logout must drop them.
Future<void> clearNativePendingQueue() async {
  try {
    await _pendingQueueChannel.invokeMethod<void>('clearPending');
  } on MissingPluginException {
    // Shortcut logging is iOS-only.
  } on PlatformException catch (e) {
    AppLogger.error('Failed to clear pending spend queue', e);
  }
}

/// Retries pending spends from the native queue that the background session couldn't confirm.
class PendingSpendDrainService {
  PendingSpendDrainService({
    required TransactionRepository repository,
    required AppEventBus appEventBus,
    MethodChannel? channel,
  }) : _repository = repository,
       _appEventBus = appEventBus,
       _channel = channel ?? _pendingQueueChannel;

  final TransactionRepository _repository;
  final AppEventBus _appEventBus;
  final MethodChannel _channel;

  bool _draining = false;

  /// A call arriving while a drain is in flight is dropped, not queued.
  Future<void> drain() async {
    if (_draining) return;
    _draining = true;
    try {
      final raw = await _channel.invokeMethod<List<Object?>>(
        'getPendingEntries',
      );
      for (final item in raw ?? const []) {
        try {
          await _retry((item as Map).cast<String, Object?>());
        } on PlatformException catch (e) {
          // One entry's failure must not abandon the rest; it stays queued.
          // MissingPluginException is a sibling type, so it still breaks out.
          AppLogger.error('Pending spend retry failed', e);
        }
      }
    } on MissingPluginException {
      // Shortcut logging is iOS-only — there is no handler on Android.
    } on PlatformException catch (e) {
      AppLogger.error('Failed to read pending spend queue', e);
    } finally {
      _draining = false;
    }
  }

  Future<void> _retry(Map<String, Object?> entry) async {
    final id = entry['id'] as String?;
    final amount = Decimal.tryParse(entry['amount']?.toString() ?? '');
    if (id == null) return;
    if (amount == null) {
      // Unparseable here is unparseable on every resume, and letting it throw
      // would abandon the entries queued behind it.
      AppLogger.error('Pending spend $id has no usable amount, dropping');
      await _channel.invokeMethod<void>('markConfirmed', {'id': id});
      return;
    }

    final occurredAt =
        DateTime.tryParse(entry['occurredAt'] as String? ?? '') ??
        DateTime.now();
    // Ages the entry off the native enqueue time, not the user-visible event
    // time: a skewed clock can put `occurredAt` in the future, which would make
    // every grace check pass and hold a doomed entry forever. Missing means a
    // pre-cap entry, which is already at least as old as `occurredAt`.
    final enqueuedAt =
        DateTime.tryParse(entry['enqueuedAt'] as String? ?? '') ?? occurredAt;

    try {
      final transaction = await _repository.createManualTransaction(
        amount: amount,
        clientEntryId: id,
        occurredAt: occurredAt,
        currency: entry['currency'] as String?,
        category: entry['category'] as String?,
        merchant: entry['merchant'] as String?,
      );
      // Before the bookkeeping, which can fail and hide a logged spend.
      _appEventBus.emit(TransactionUpdatedEvent(transaction));
      await _channel.invokeMethod<void>('markConfirmed', {'id': id});
    } on ApiException catch (e) {
      if (_isRetryable(e)) {
        // Leave it queued — the next resume retries it.
        AppLogger.warning('Pending spend $id not yet confirmed: ${e.message}');
        return;
      }
      // A rejection is as often a contract bug we ship a fix for as a genuinely
      // bad entry, so give the fix a window to land before losing the spend.
      if (DateTime.now().difference(enqueuedAt) < _rejectionGrace) {
        AppLogger.warning('Pending spend $id rejected, holding: ${e.message}');
        return;
      }
      AppLogger.error('Pending spend $id rejected, dropping: ${e.message}', e);
      await _channel.invokeMethod<void>('markConfirmed', {'id': id});
    }
  }

  /// How long a rejected entry stays queued before it is given up on.
  static const _rejectionGrace = Duration(days: 7);

  /// Every other 4xx means the server will never accept this entry as written.
  static bool _isRetryable(ApiException e) =>
      e is NetworkException ||
      e is ServerException ||
      // A missing route means the backend is behind the app, not that the
      // spend is bad — dropping it here would lose the user's entry.
      e is NotFoundException ||
      e is UnauthorizedException ||
      e is AccountPendingDeletionException ||
      e.code == BackendErrorCode.rateLimited ||
      e.retryAfter != null;
}
