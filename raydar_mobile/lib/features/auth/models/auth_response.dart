import 'package:raydar_mobile/core/models/models.dart';

class AuthResponse {
  const AuthResponse({required this.user, required this.token});

  final User user;
  final AuthToken token;

  factory AuthResponse.fromJson(Map<String, dynamic> json) {
    return AuthResponse(
      user: User.fromJson(json['user'] as Map<String, dynamic>),
      token: AuthToken.fromJson(json['token'] as Map<String, dynamic>),
    );
  }
}
