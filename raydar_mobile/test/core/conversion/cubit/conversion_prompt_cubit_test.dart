import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/conversion/conversion_prompt_store.dart';
import 'package:raydar_mobile/core/conversion/cubit/conversion_prompt_cubit.dart';
import 'package:raydar_mobile/core/conversion/cubit/conversion_prompt_state.dart';

class MockConversionPromptStore extends Mock implements ConversionPromptStore {}

const _req1 = PromptRequest(
  triggerId: 'multi_currency',
  contextLine: 'You have 3 currencies',
);
const _req2 = PromptRequest(
  triggerId: 'tenure',
  contextLine: 'You have been here a month',
);

void main() {
  late MockConversionPromptStore store;

  setUp(() {
    store = MockConversionPromptStore();
    when(() => store.withinGlobalCap()).thenAnswer((_) async => true);
    when(() => store.markShown(any())).thenAnswer((_) async {});
  });

  ConversionPromptCubit build() => ConversionPromptCubit(store: store);

  test('initial state: pending null, isPresenting false', () {
    expect(build().state.pending, isNull);
    expect(build().state.isPresenting, isFalse);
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
      'within cap: returns request, marks shown, emits isPresenting=true with pending=null',
      build: build,
      act: (c) async {
        c.request(_req1);
        await c.beginPresenting();
      },
      verify: (c) {
        expect(c.state.isPresenting, isTrue);
        expect(c.state.pending, isNull);
        verify(() => store.markShown('multi_currency')).called(1);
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
      'cap exhausted: returns null, no markShown, emits isPresenting=false pending=null',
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
      },
    );

    blocTest<ConversionPromptCubit, ConversionPromptState>(
      'endPresenting when queue empty sets pending=null, isPresenting=false',
      build: build,
      act: (c) async {
        c.request(_req1);
        await c.beginPresenting();
        c.endPresenting();
      },
      verify: (c) {
        expect(c.state.isPresenting, isFalse);
        expect(c.state.pending, isNull);
      },
    );
  });

  group('queue drop on cap exhausted', () {
    test(
      'endPresenting sets pending; cap check happens at next beginPresenting',
      () async {
        // Cap is open initially for markShown; close it for the second beginPresenting.
        var capCallCount = 0;
        when(() => store.withinGlobalCap()).thenAnswer((_) async {
          capCallCount++;
          // First call (from beginPresenting req1): within cap.
          // Second call (from beginPresenting req2): exhausted.
          return capCallCount == 1;
        });

        final cubit = build();
        cubit.request(_req1);
        await cubit.beginPresenting(); // presents req1, increments cap

        cubit.request(_req2); // enqueued
        cubit.endPresenting(); // drains req2 into pending

        expect(cubit.state.pending, _req2);
        expect(cubit.state.isPresenting, isFalse);

        // The drop happens at the next beginPresenting, not at endPresenting.
        final result = await cubit.beginPresenting();
        expect(result, isNull);
        expect(cubit.state.pending, isNull);
        verifyNever(() => store.markShown('tenure'));

        await cubit.close();
      },
    );
  });
}
