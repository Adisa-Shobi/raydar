String? appendPinDigit(String current, String digit, {required int max}) {
  if (current.length >= max) return null;
  return current + digit;
}

String? trimLastPinDigit(String current) {
  if (current.isEmpty) return null;
  return current.substring(0, current.length - 1);
}
