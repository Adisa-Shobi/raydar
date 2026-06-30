import 'dart:convert';
import 'dart:typed_data';

import 'package:cryptography/cryptography.dart';

/// PBKDF2-HMAC-SHA256 key derivation. `cryptography_flutter` (set up in main.dart)
/// runs it off the UI thread — natively on Android, in a background isolate on iOS.
class Pbkdf2Hasher {
  const Pbkdf2Hasher();

  Future<Uint8List> derive({
    required String pin,
    required List<int> salt,
    required int iterations,
    required int bits,
  }) async {
    final pbkdf2 = Pbkdf2(
      macAlgorithm: Hmac.sha256(),
      iterations: iterations,
      bits: bits,
    );
    final key = await pbkdf2.deriveKey(
      secretKey: SecretKey(utf8.encode(pin)),
      nonce: salt,
    );
    return Uint8List.fromList(await key.extractBytes());
  }
}
