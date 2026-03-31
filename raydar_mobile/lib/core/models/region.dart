class Region {
  const Region({required this.code, required this.name});

  final String code;
  final String name;

  factory Region.fromJson(Map<String, dynamic> json) {
    return Region(code: json['code'] as String, name: json['name'] as String);
  }
}
