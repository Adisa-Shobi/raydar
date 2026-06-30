bool isLockoutActive(DateTime? until, {required DateTime Function() now}) {
  if (until == null) return false;
  return now().isBefore(until.toUtc());
}

DateTime defaultNow() => DateTime.now().toUtc();
