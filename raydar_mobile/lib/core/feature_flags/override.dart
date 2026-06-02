Map<String, bool> parseOverride(String s) {
  if (s.isEmpty) return const {};
  final out = <String, bool>{};
  for (final pair in s.split(',')) {
    // Split on the FIRST '=' only, matching Go's strings.Cut. This keeps the
    // two parsers in lockstep so `FEATURE_FLAGS_OVERRIDE=foo=bar` behaves the
    // same on both sides (bar is interpreted as the value).
    final eq = pair.indexOf('=');
    if (eq < 0) continue;
    final key = pair.substring(0, eq).trim();
    final value = pair.substring(eq + 1).trim().toLowerCase();
    if (key.isEmpty) continue;
    if (value == 'true' || value == '1' || value == 'on') {
      out[key] = true;
    } else if (value == 'false' || value == '0' || value == 'off') {
      out[key] = false;
    }
  }
  return out;
}
