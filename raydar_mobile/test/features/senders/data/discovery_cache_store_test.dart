import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/features/senders/data/discovery_cache_store.dart';

void main() {
  group('DiscoveryCacheStore', () {
    late DiscoveryCacheStore store;

    setUp(() async {
      SharedPreferences.setMockInitialValues({});
      final prefs = await SharedPreferences.getInstance();
      store = DiscoveryCacheStore(prefs);
    });

    test('round-trips candidates', () async {
      const candidate = SenderCandidate(
        displayName: 'Stanchart',
        email: 'alerts@stanchart.com',
        count: 5,
      );
      await store.saveCandidates([candidate]);
      final result = store.getCandidates();
      expect(result, hasLength(1));
      expect(result.first.email, candidate.email);
    });

    test('getCandidates returns empty on malformed cache', () async {
      final prefs = await SharedPreferences.getInstance();
      await prefs.setString('discovery_candidates', 'not json');
      expect(store.getCandidates(), isEmpty);
    });

    test('discoveredAt survives a UTC round-trip without drift', () async {
      await store.saveCandidates(const []);
      final now = DateTime.now();
      final saved = store.getDiscoveredAt()!;
      expect(saved.difference(now).inSeconds.abs(), lessThan(2));
    });

    test('retryAfterUntil survives a UTC round-trip without drift', () async {
      final until = DateTime.now().add(const Duration(minutes: 15));
      await store.saveRetryAfterUntil(until);
      final saved = store.getRetryAfterUntil()!;
      expect(saved.difference(until).inSeconds.abs(), lessThan(2));
    });

    test(
      'clear() removes candidates, discoveredAt, and retryAfterUntil',
      () async {
        await store.saveCandidates(const []);
        await store.saveRetryAfterUntil(DateTime.now());
        await store.clear();
        expect(store.getCandidates(), isEmpty);
        expect(store.getDiscoveredAt(), isNull);
        expect(store.getRetryAfterUntil(), isNull);
      },
    );
  });
}
