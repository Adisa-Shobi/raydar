/// Whole days remaining until [end], rounded up so the final 24h reads "1
/// day". Zero once [end] has passed, never negative.
int trialDaysLeft(DateTime end, DateTime now) {
  final remaining = end.difference(now);
  if (remaining.inMinutes <= 0) return 0;
  return (remaining.inMinutes / (60 * 24)).ceil();
}
