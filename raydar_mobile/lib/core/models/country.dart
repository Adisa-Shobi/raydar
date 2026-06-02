/// A country reference entry: ISO 3166-1 alpha-2 code + English common name.
///
/// The rest of the app depends only on this model; the underlying data source
/// lives behind [CountryCatalog] and is swappable.
class Country {
  const Country({required this.code, required this.name});

  /// ISO 3166-1 alpha-2, uppercase (e.g. 'NG').
  final String code;
  final String name;
}
