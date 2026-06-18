# How to add a conversion trigger

A conversion trigger fires when a specific condition is met and decides whether to surface the Plus paywall to a free user. The core engine, bus, and presentation are wired once — adding a new trigger requires four mechanical steps.

## Steps

### 1. Emit a fact (or reuse an existing one)

If the trigger observes something already on the bus, skip this step. For example, `RecurringTrigger` would reuse `TransactionsLoaded.recurringCount` — no new wiring needed.

To add a new fact, add a subclass to `lib/core/conversion/conversion_event.dart`:

```dart
class AppThresholdReached extends ConversionEvent {
  const AppThresholdReached({required this.transactionCount});
  final int transactionCount;
}
```

Then emit it from the relevant cubit (inject `ConversionEventBus`, emit on success — not on refresh/search):

```dart
_conversionBus.emit(AppThresholdReached(transactionCount: page.total));
```

### 2. Implement `ConversionTrigger`

Create `lib/core/conversion/triggers/my_trigger.dart`:

```dart
class MyTrigger implements ConversionTrigger {
  @override
  String get id => 'my_trigger'; // stable key for flag + cooldown store

  @override
  Flag get flag => Flag.conversionMyTrigger; // per-trigger kill-switch

  @override
  bool observes(ConversionEvent event) => event is MyFact;

  @override
  Future<TriggerDecision> evaluate(
    ConversionEvent event,
    ConversionGate gate,
  ) async {
    final e = event as MyFact;
    // Gate order: sync first, storage last.
    if (!gate.flagEnabled(flag)) return TriggerDecision.suppress();
    if (!gate.isFree) return TriggerDecision.suppress();
    if (e.someCount < _threshold) return TriggerDecision.suppress();
    if (!await gate.cooldownElapsed(id)) return TriggerDecision.suppress();
    return TriggerDecision.show('Your context line here.');
  }

  static const int _threshold = 5;
}
```

**Gate ordering rule:** always check sync gates (`flagEnabled`, `isFree`, threshold) before the async `cooldownElapsed` storage read. This keeps the hot path free of I/O for suppressed triggers.

### 3. Register in `conversion_registry.dart`

```dart
List<ConversionTrigger> buildTriggers() => [
  MultiCurrencyTrigger(),
  TenureTrigger(),
  MyTrigger(), // add here
];
```

### 4. Add a `Flag` constant

In `lib/core/feature_flags/flag.dart`, add (default `false`):

```dart
static const conversionMyTrigger = Flag(
  key: 'enable_conversion_my_trigger',
  defaultValue: false,
);
```

That's it. No changes to the engine, bus, or presentation layer.

## Anti-spam guarantees (built-in, no action needed)

- **Per-trigger cooldown:** defaults to 14 days; override via `cooldownElapsed(id, cooldown: Duration(days: 7))`.
- **Global session cap:** ≤ 1 prompt per cold start, regardless of how many triggers qualify.
- **Single-flight:** the cubit queues concurrent requests; the second is only shown after the first sheet closes, and only if the session cap hasn't been reached.
- **Plus users:** `gate.isFree` is always `false` for Plus subscribers (including trials) — triggers suppress automatically.

## Testing

Add `test/core/conversion/triggers/my_trigger_test.dart`. Test the full decision matrix:

- `observes(MyFact(...))` → true; `observes(OtherFact(...))` → false.
- Flag off → suppress.
- Plus user → suppress.
- Below threshold → suppress.
- Within cooldown → suppress.
- Free + flag on + over threshold + not in cooldown → `show` with the expected context line.

See `test/core/conversion/triggers/multi_currency_trigger_test.dart` for the reference pattern.
