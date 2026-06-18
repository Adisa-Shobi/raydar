/// Domain facts published to the conversion bus. Emit sites publish raw
/// observations; triggers own the policy that acts on them.
sealed class ConversionEvent {
  const ConversionEvent();
}

class TransactionsLoaded extends ConversionEvent {
  const TransactionsLoaded({required this.recurringCount});

  final int recurringCount;
}

class AppSessionStarted extends ConversionEvent {
  const AppSessionStarted({required this.accountAgeDays});
  final int accountAgeDays;
}
