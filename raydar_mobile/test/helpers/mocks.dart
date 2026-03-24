import 'package:google_sign_in/google_sign_in.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';

class MockAuthRepository extends Mock implements AuthRepository {}

class MockAuthCubit extends Mock implements AuthCubit {}

class MockGoogleSignIn extends Mock implements GoogleSignIn {}

class MockGoogleSignInAccount extends Mock implements GoogleSignInAccount {}

/// A reusable fake [User] for tests.
const testUser = User(
  id: 'user-123',
  email: 'test@example.com',
  provider: 'email',
  emailVerified: true,
  onboardingComplete: true,
  notificationTopic: 'topic-123',
);
