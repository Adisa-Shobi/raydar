import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/conversion/conversion_event.dart';
import 'package:raydar_mobile/core/conversion/conversion_event_bus.dart';

void main() {
  group('ConversionEventBus', () {
    late ConversionEventBus bus;

    setUp(() => bus = ConversionEventBus());
    tearDown(() => bus.dispose());

    test(
      'on<TransactionsLoaded> receives TransactionsLoaded, not AppSessionStarted',
      () async {
        final received = <TransactionsLoaded>[];
        final sub = bus.on<TransactionsLoaded>().listen(received.add);

        bus.emit(const TransactionsLoaded(recurringCount: 0));
        bus.emit(const AppSessionStarted(accountAgeDays: 10));

        await Future<void>.delayed(Duration.zero);
        await sub.cancel();

        expect(received, hasLength(1));
        expect(received.first.recurringCount, 0);
      },
    );

    test(
      'on<AppSessionStarted> receives AppSessionStarted, not TransactionsLoaded',
      () async {
        final received = <AppSessionStarted>[];
        final sub = bus.on<AppSessionStarted>().listen(received.add);

        bus.emit(const TransactionsLoaded(recurringCount: 0));
        bus.emit(const AppSessionStarted(accountAgeDays: 10));

        await Future<void>.delayed(Duration.zero);
        await sub.cancel();

        expect(received, hasLength(1));
        expect(received.first.accountAgeDays, 10);
      },
    );

    test('multiple listeners can subscribe to the same type', () async {
      final a = <TransactionsLoaded>[];
      final b = <TransactionsLoaded>[];
      final subA = bus.on<TransactionsLoaded>().listen(a.add);
      final subB = bus.on<TransactionsLoaded>().listen(b.add);

      bus.emit(const TransactionsLoaded(recurringCount: 0));

      await Future<void>.delayed(Duration.zero);
      await subA.cancel();
      await subB.cancel();

      expect(a, hasLength(1));
      expect(b, hasLength(1));
    });

    test('emit after dispose does not throw', () {
      bus.dispose();
      expect(
        () => bus.emit(const AppSessionStarted(accountAgeDays: 5)),
        returnsNormally,
      );
    });
  });
}
