import 'package:raydar_mobile/core/models/models.dart';
import 'package:world_countries/world_countries.dart' as wc;

/// Offline ISO 3166-1 country catalog, sorted by name.
///
/// Wraps the `world_countries` package so the rest of the app depends only on
/// [Country]. Swapping the data source means editing this one file. Data is
/// compile-time const in the package, so building the list is cheap and needs
/// no async init or network.
class CountryCatalog {
  CountryCatalog._();

  static final List<Country> all = List.unmodifiable(
    wc.WorldCountry.list
        .map((c) => Country(code: c.codeShort, name: c.name.common))
        .toList()
      ..sort((a, b) => a.name.compareTo(b.name)),
  );

  /// Resolves a display name for an ISO 3166-1 alpha-2 code, or null.
  static String? nameForCode(String code) {
    final upper = code.toUpperCase();
    for (final c in all) {
      if (c.code == upper) return c.name;
    }
    return null;
  }
}
