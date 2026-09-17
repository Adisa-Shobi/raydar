import 'package:decimal/decimal.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/events/app_event.dart';
import 'package:raydar_mobile/core/native/pending_spend_drain_service.dart';
import 'package:raydar_mobile/core/network/network.dart';

import '../../helpers/mocks.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(() {
    registerFallbackValue(Decimal.zero);
    registerFallbackValue(const DataRefreshRequestedEvent());
  });

  const channel = MethodChannel('com.raydar.pendingQueue');
  late MockTransactionRepository repository;
  late MockAppEventBus eventBus;
  late PendingSpendDrainService service;
  late List<MethodCall> markedConfirmed;

  List<Map<String, Object?>> pending = [];

  setUp(() {
    repository = MockTransactionRepository();
    eventBus = MockAppEventBus();
    markedConfirmed = [];
    pending = [];
    service = PendingSpendDrainService(
      repository: repository,
      appEventBus: eventBus,
      channel: channel,
    );

    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, (call) async {
          if (call.method == 'getPendingEntries') return pending;
          if (call.method == 'markConfirmed') {
            markedConfirmed.add(call);
            return null;
          }
          throw MissingPluginException();
        });
  });

  tearDown(() {
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, null);
  });

  test('posts each pending entry reusing its native id as clientEntryId, '
      'then marks it confirmed', () async {
    pending = [
      {
        'id': 'native-id-1',
        'amount': '4.20',
        'currency': 'USD',
        'occurredAt': DateTime(2026, 1, 1).toIso8601String(),
        'category': 'Food',
        'merchant': null,
      },
    ];
    when(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
      ),
    ).thenAnswer((_) async => testTransactions.first);

    await service.drain();

    final captured = verify(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: captureAny(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
      ),
    ).captured;
    expect(captured, ['native-id-1']);
    expect(markedConfirmed, hasLength(1));
    expect(markedConfirmed.single.arguments, {'id': 'native-id-1'});
    verify(
      () => eventBus.emit(any(that: isA<TransactionUpdatedEvent>())),
    ).called(1);
  });

  test('drops a permanently-rejected entry so it stops retrying', () async {
    pending = [
      {
        'id': 'native-id-3',
        'amount': '1.00',
        'currency': 'XXX',
        'occurredAt': DateTime(2026, 1, 1).toIso8601String(),
      },
    ];
    when(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
      ),
    ).thenThrow(const ValidationException(message: 'unsupported currency'));

    await service.drain();

    expect(markedConfirmed, hasLength(1));
    expect(markedConfirmed.single.arguments, {'id': 'native-id-3'});
    verifyNever(() => eventBus.emit(any()));
  });

  // A rejection right after logging is far more likely a contract bug we are
  // about to fix than a spend the server will never take.
  test('holds a freshly rejected entry instead of dropping it', () async {
    pending = [
      {
        'id': 'native-id-4',
        'amount': '1.00',
        'occurredAt': DateTime.now()
            .subtract(const Duration(hours: 1))
            .toIso8601String(),
      },
    ];
    when(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
      ),
    ).thenThrow(const ValidationException(message: 'client_entry_id invalid'));

    await service.drain();

    expect(markedConfirmed, isEmpty);
  });

  // A skewed clock can stamp occurredAt in the future, which would make every
  // grace check pass and hold a doomed entry forever. Ageing runs off the
  // native enqueue time instead.
  test('drops a future-dated entry that was enqueued long ago', () async {
    pending = [
      {
        'id': 'native-id-5',
        'amount': '1.00',
        'occurredAt': DateTime.now()
            .add(const Duration(days: 400))
            .toIso8601String(),
        'enqueuedAt': DateTime(2026, 1, 1).toIso8601String(),
      },
    ];
    when(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
      ),
    ).thenThrow(const ValidationException(message: 'occurred_at out of range'));

    await service.drain();

    expect(markedConfirmed, hasLength(1));
    expect(markedConfirmed.single.arguments, {'id': 'native-id-5'});
  });

  test('keeps a 5xx-rejected entry queued for the next resume', () async {
    pending = [
      {
        'id': 'native-id-2',
        'amount': '1.00',
        'currency': 'USD',
        'occurredAt': DateTime(2026, 1, 1).toIso8601String(),
      },
    ];
    when(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
      ),
    ).thenThrow(const ServerException(message: 'nope'));

    await service.drain();

    expect(markedConfirmed, isEmpty);
    verifyNever(() => eventBus.emit(any()));
  });

  // The row is already on the server by then, so the UI is told either way.
  test('keeps draining when markConfirmed fails on an earlier entry', () async {
    pending = [
      {
        'id': 'fails-confirm',
        'amount': '1.00',
        'currency': 'USD',
        'occurredAt': DateTime(2026, 1, 1).toIso8601String(),
      },
      {
        'id': 'native-id-6',
        'amount': '2.00',
        'currency': 'USD',
        'occurredAt': DateTime(2026, 1, 1).toIso8601String(),
      },
    ];
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, (call) async {
          if (call.method == 'getPendingEntries') return pending;
          if (call.method == 'markConfirmed') {
            final args = (call.arguments as Map).cast<String, Object?>();
            if (args['id'] == 'fails-confirm') {
              throw PlatformException(code: 'IO_ERROR');
            }
            markedConfirmed.add(call);
            return null;
          }
          throw MissingPluginException();
        });
    when(
      () => repository.createManualTransaction(
        amount: any(named: 'amount'),
        currency: any(named: 'currency'),
        clientEntryId: any(named: 'clientEntryId'),
        occurredAt: any(named: 'occurredAt'),
        category: any(named: 'category'),
        merchant: any(named: 'merchant'),
      ),
    ).thenAnswer((_) async => testTransactions.first);

    await service.drain();

    expect(markedConfirmed, hasLength(1));
    expect(markedConfirmed.single.arguments, {'id': 'native-id-6'});
    verify(
      () => eventBus.emit(any(that: isA<TransactionUpdatedEvent>())),
    ).called(2);
  });

  test(
    'is reentrant-safe: a drain already in flight drops a concurrent call',
    () async {
      pending = [
        {
          'id': 'a',
          'amount': '1.00',
          'currency': 'USD',
          'occurredAt': DateTime.now().toIso8601String(),
        },
      ];
      when(
        () => repository.createManualTransaction(
          amount: any(named: 'amount'),
          currency: any(named: 'currency'),
          clientEntryId: any(named: 'clientEntryId'),
          occurredAt: any(named: 'occurredAt'),
          category: any(named: 'category'),
          merchant: any(named: 'merchant'),
        ),
      ).thenAnswer((_) async {
        await Future<void>.delayed(const Duration(milliseconds: 20));
        return testTransactions.first;
      });

      final first = service.drain();
      final second = service.drain();
      await Future.wait([first, second]);

      verify(
        () => repository.createManualTransaction(
          amount: any(named: 'amount'),
          currency: any(named: 'currency'),
          clientEntryId: any(named: 'clientEntryId'),
          occurredAt: any(named: 'occurredAt'),
          category: any(named: 'category'),
          merchant: any(named: 'merchant'),
        ),
      ).called(1);
    },
  );
}
