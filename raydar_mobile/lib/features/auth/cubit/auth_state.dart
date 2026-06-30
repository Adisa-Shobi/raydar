import 'package:raydar_mobile/core/models/models.dart';

enum AuthStatus { unknown, authenticated, unauthenticated, loggingOut }

class AuthState {
  const AuthState({this.status = AuthStatus.unknown, this.user});

  final AuthStatus status;
  final User? user;

  String? get userEmail => user?.email;
  String? get userName => user?.name;

  AuthState copyWith({AuthStatus? status, User? user}) {
    return AuthState(status: status ?? this.status, user: user ?? this.user);
  }
}
