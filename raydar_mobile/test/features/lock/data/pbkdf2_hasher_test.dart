import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/features/lock/data/pbkdf2_hasher.dart';

String _hex(List<int> bytes) =>
    bytes.map((b) => b.toRadixString(16).padLeft(2, '0')).join();

void main() {
  // Standard PBKDF2-HMAC-SHA256 test vectors (P="password", S="salt").
  // Verifies the hasher produces spec-correct bytes, so a hash made by the
  // native (webcrypto) path verifies identically to the pure-Dart path and to
  // any previously stored hash.
  group('Pbkdf2Hasher (PBKDF2-HMAC-SHA256 vectors)', () {
    const hasher = Pbkdf2Hasher();

    test('c=1, dkLen=32', () async {
      final out = await hasher.derive(
        pin: 'password',
        salt: utf8.encode('salt'),
        iterations: 1,
        bits: 256,
      );
      expect(
        _hex(out),
        '120fb6cffcf8b32c43e7225256c4f837a86548c92ccc35480805987cb70be17b',
      );
    });

    test('c=2, dkLen=32', () async {
      final out = await hasher.derive(
        pin: 'password',
        salt: utf8.encode('salt'),
        iterations: 2,
        bits: 256,
      );
      expect(
        _hex(out),
        'ae4d0c95af6b46d32d0adff928f06dd02a303f8ef3c251dfd6e2d85a95474c43',
      );
    });
  });
}
