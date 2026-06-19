import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/conversion/conversion_prompt_store.dart';
import 'package:raydar_mobile/core/conversion/cubit/conversion_prompt_cubit.dart';
import 'package:raydar_mobile/core/conversion/cubit/conversion_prompt_state.dart';
import 'package:raydar_mobile/core/conversion/prompt_style.dart';

class MockConversionPromptStore extends Mock implements ConversionPromptStore {}

const _req1 = PromptRequest(
  triggerId: 'multi_currency',
  contextLine: 'You have 3 currencies',
  style: PromptStyle.banner,
);
const _req2 = PromptRequest(
  triggerId: 'tenure',
  contextLine: 'You have been here a month',
  style: PromptStyle.banner,
);

void main() {
  late MockConversionPromptStore store;

  setUp(() {
    store = MockConversionPromptStore();
    when(() => store.withinGlobalCap()).thenAnswer((_) async => true);
    when(() => store.markShown(any())).thenAnswer((_) async {});
    when(() => store.snooze(any())).thenAnswer((_) async {});
  });

  ConversionPromptCubit build() => ConversionPromptCubit(store: store);

  test('initial state: pending null, isPresenting false, active null', () {
    expect(build().state.pending, isNull);
    expect(build().state.isPresenting, isFalse);
    expect(build().state.active, isNull);
  });

  group('request', () {
    blocTest<ConversionPromptCubit, ConversionPromptState>(
      'while idle sets pending, keeps isPresenting false',
      build: build,
      act: (c) => c.request(_req1),
      expect: () => [
        isA<ConversionPromptState>()
            .having((s) => s.pending, 'pending', _req1)
            .having((s) => s.isPresenting, 'isPresenting', isFalse),
      ],
    );

    blocTest<ConversionPromptCubit, ConversionPromptState>(
      'while presenting enqueues without emitting',
      build: build,
      act: (c) async {
        c.request(_req1);
        await c.beginPresenting(); // set isPresenting = true
        c.request(_req2); // should enqueue, not emit
      },
      // After beginPresenting: pending=null, isPresenting=true (1 emit from request + 1 from beginPresenting)
      // After second request: no new emit
      verify: (c) {
        expect(c.state.isPresenting, isTrue);
        expect(c.state.pending, isNull);
      },
    );
  });

  group('beginPresenting', () {
    blocTest<ConversionPromptCubit, ConversionPromptState>(
      'within cap: claims slot, sets active=req, isPresenting=true, pending=null, no markShown',
      build: build,
      act: (c) async {
        c.request(_req1);
        await c.beginPresenting();
      },
      verify: (c) {
        expect(c.state.isPresenting, isTrue);
        expect(c.state.pending, isNull);
        expect(c.state.active, _req1);
        verifyNever(() => store.markShown(any()));
      },
    );

    test(
      'beginPresenting returns the request when cap is not exhausted',
      () async {
        final cubit = build();
        cubit.request(_req1);
        final result = await cubit.beginPresenting();
        expect(result, _req1);
        await cubit.close();
      },
    );

    blocTest<ConversionPromptCubit, ConversionPromptState>(
      'cap exhausted: returns null, no markShown, active remains null',
      setUp: () =>
          when(() => store.withinGlobalCap()).thenAnswer((_) async => false),
      build: build,
      act: (c) async {
        c.request(_req1);
        await c.beginPresenting();
      },
      verify: (c) {
        expect(c.state.isPresenting, isFalse);
        expect(c.state.pending, isNull);
        expect(c.state.active, isNull);
        verifyNever(() => store.markShown(any()));
      },
    );

    test('beginPresenting returns null when cap is exhausted', () async {
      when(() => store.withinGlobalCap()).thenAnswer((_) async => false);
      final cubit = build();
      cubit.request(_req1);
      final result = await cubit.beginPresenting();
      expect(result, isNull);
      await cubit.close();
    });
  });

  group('confirmShown', () {
    test('delegates to store.markShown with the trigger id', () async {
      final cubit = build();
      cubit.request(_req1);
      await cubit.beginPresenting();
      await cubit.confirmShown(_req1.triggerId);
      verify(() => store.markShown(_req1.triggerId)).called(1);
      await cubit.close();
    });
  });

  group('snooze', () {
    test('delegates to store.snooze with the trigger id', () async {
      final cubit = build();
      cubit.request(_req1);
      await cubit.beginPresenting();
      await cubit.snooze(_req1.triggerId);
      verify(() => store.snooze(_req1.triggerId)).called(1);
      verifyNever(() => store.markShown(any()));
      await cubit.close();
    });
  });

  group('dropped-on-unmount regression', () {
    test(
      'cancelPending from an unclaimed pending releases the slot (unmount guard)',
      () async {
        final cubit = build();
        cubit.request(_req1); // pending = req1, never claimed
        cubit
            .cancelPending(); // guard path: root unmounted before beginPresenting
        expect(cubit.state.pending, isNull);
        expect(cubit.state.active, isNull);
        expect(cubit.state.isPresenting, isFalse);
        verifyNever(() => store.markShown(any()));
        await cubit.close();
      },
    );

    test(
      'cancelPending while actively presenting clears active and isPresenting',
      () async {
        final cubit = build();
        cubit.request(_req1);
        await cubit.beginPresenting(); // slot claimed, active = req1
        expect(cubit.state.active, _req1);
        expect(cubit.state.isPresenting, isTrue);

        // Simulates root context unmounting while a banner is on screen.
        cubit.cancelPending();
        expect(cubit.state.active, isNull);
        expect(cubit.state.isPresenting, isFalse);
        expect(cubit.state.pending, isNull);
        verifyNever(() => store.markShown(any()));
        await cubit.close();
      },
    );

    test(
      'beginPresenting then endPresenting without confirmShown leaves markShown uncalled and isPresenting false',
      () async {
        final cubit = build();
        cubit.request(_req1);
        await cubit.beginPresenting();
        cubit
            .endPresenting(); // simulates the finally-block firing without confirmShown
        expect(cubit.state.isPresenting, isFalse);
        expect(cubit.state.active, isNull);
        verifyNever(() => store.markShown(any()));
        await cubit.close();
      },
    );
  });

  group('single-flight queue', () {
    blocTest<ConversionPromptCubit, ConversionPromptState>(
      'endPresenting drains queue into pending',
      build: build,
      act: (c) async {
        c.request(_req1);
        await c.beginPresenting();
        c.request(_req2); // enqueued while presenting
        c.endPresenting();
      },
      verify: (c) {
        expect(c.state.isPresenting, isFalse);
        expect(c.state.pending, _req2);
        expect(c.state.active, isNull);
      },
    );

    blocTest<ConversionPromptCubit, ConversionPromptState>(
      'endPresenting when queue empty sets pending=null, isPresenting=false, active=null',
      build: build,
      act: (c) async {
        c.request(_req1);
        await c.beginPresenting();
        c.endPresenting();
      },
      verify: (c) {
        expect(c.state.isPresenting, isFalse);
        expect(c.state.pending, isNull);
        expect(c.state.active, isNull);
      },
    );
  });

  group('presentation gate', () {
    test(
      'pause then request keeps pending with isPaused true; resume flips isPaused false',
      () async {
        final cubit = build();
        cubit.pausePresentation('lock');
        expect(cubit.state.isPaused, isTrue);

        cubit.request(_req1);
        expect(cubit.state.pending, _req1);
        expect(cubit.state.isPaused, isTrue);

        cubit.resumePresentation('lock');
        expect(cubit.state.isPaused, isFalse);
        expect(cubit.state.pending, _req1); // pending survives resume
        await cubit.close();
      },
    );

    test(
      'two reasons compose — both must be released to clear the gate',
      () async {
        final cubit = build();
        cubit.pausePresentation('a');
        cubit.pausePresentation('b');
        expect(cubit.state.isPaused, isTrue);

        cubit.resumePresentation('a');
        expect(cubit.state.isPaused, isTrue); // 'b' still held

        cubit.resumePresentation('b');
        expect(cubit.state.isPaused, isFalse);
        await cubit.close();
      },
    );

    test('resuming an unheld reason is a no-op', () async {
      final cubit = build();
      // Gate was never paused; resuming should not emit.
      final states = <ConversionPromptState>[];
      final sub = cubit.stream.listen(states.add);
      cubit.resumePresentation('never_held');
      expect(states, isEmpty);
      expect(cubit.state.isPaused, isFalse);
      await sub.cancel();
      await cubit.close();
    });

    test('duplicate pause reason is idempotent', () async {
      final cubit = build();
      cubit.pausePresentation('lock');
      final states = <ConversionPromptState>[];
      final sub = cubit.stream.listen(states.add);
      cubit.pausePresentation('lock'); // already held — should not emit
      expect(states, isEmpty);
      await sub.cancel();
      await cubit.close();
    });
  });

  group('queue drop on cap exhausted', () {
    test(
      'endPresenting sets pending; cap check happens at next beginPresenting',
      () async {
        var capCallCount = 0;
        when(() => store.withinGlobalCap()).thenAnswer((_) async {
          capCallCount++;
          return capCallCount == 1; // first call open, second exhausted
        });

        final cubit = build();
        cubit.request(_req1);
        await cubit.beginPresenting(); // claims slot for req1

        cubit.request(_req2); // enqueued
        cubit.endPresenting(); // drains req2 into pending

        expect(cubit.state.pending, _req2);
        expect(cubit.state.isPresenting, isFalse);
        expect(cubit.state.active, isNull);

        // The drop happens at the next beginPresenting, not at endPresenting.
        final result = await cubit.beginPresenting();
        expect(result, isNull);
        expect(cubit.state.pending, isNull);
        expect(cubit.state.active, isNull);
        verifyNever(() => store.markShown('tenure'));

        await cubit.close();
      },
    );

    test(
      'cap exhausted clears the queue so stale prompts cannot resurface',
      () async {
        var capCallCount = 0;
        when(() => store.withinGlobalCap()).thenAnswer((_) async {
          capCallCount++;
          return capCallCount == 1; // first open, rest exhausted
        });

        final cubit = build();
        cubit.request(_req1);
        await cubit.beginPresenting(); // claims req1 (cap open)

        cubit.request(_req2); // enqueued
        cubit.request(
          const PromptRequest(
            triggerId: 'third',
            contextLine: 'x',
            style: PromptStyle.modal,
          ),
        ); // enqueued
        cubit.endPresenting(); // drains req2 into pending; 'third' still queued
        expect(cubit.state.pending, _req2);

        final result = await cubit
            .beginPresenting(); // cap closed → clear queue
        expect(result, isNull);
        expect(cubit.state.pending, isNull);
        expect(cubit.state.active, isNull);

        cubit.endPresenting(); // queue was cleared — nothing resurfaces
        expect(cubit.state.pending, isNull);

        await cubit.close();
      },
    );
  });
}
