import 'package:google_sign_in/google_sign_in.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

class MockAuthRepository extends Mock implements AuthRepository {}

class MockAuthCubit extends Mock implements AuthCubit {}

class MockGoogleSignIn extends Mock implements GoogleSignIn {}

class MockGoogleSignInAccount extends Mock implements GoogleSignInAccount {}

class MockSenderRepository extends Mock implements SenderRepository {}

class MockOnboardingRepository extends Mock implements OnboardingRepository {}

/// A reusable fake [User] for tests.
const testUser = User(
  id: 'user-123',
  email: 'test@example.com',
  provider: 'email',
  emailVerified: true,
  onboardingComplete: true,
  notificationTopic: 'topic-123',
);

/// Reusable test fixtures for sender-related tests.
final testRegions = [
  const Region(code: 'us', name: 'United States'),
  const Region(code: 'gb', name: 'United Kingdom'),
  const Region(code: 'ng', name: 'Nigeria'),
];

final testTemplates = [
  SenderTemplate(
    id: 'tmpl-1',
    providerName: 'Chase Bank',
    senderEmail: 'alerts@chase.com',
    version: 1,
    isCurrent: true,
    regions: const ['us'],
    createdAt: DateTime(2025, 1, 1),
  ),
  SenderTemplate(
    id: 'tmpl-2',
    providerName: 'Barclays',
    senderEmail: 'noreply@barclays.co.uk',
    version: 1,
    isCurrent: true,
    regions: const ['gb'],
    createdAt: DateTime(2025, 1, 1),
  ),
  SenderTemplate(
    id: 'tmpl-3',
    providerName: 'Access Bank',
    senderEmail: 'alerts@accessbank.com',
    version: 1,
    isCurrent: true,
    regions: const ['ng'],
    createdAt: DateTime(2025, 1, 1),
  ),
];

final testSender = Sender(
  id: 'sender-1',
  userId: 'user-123',
  providerName: 'Chase Bank',
  emailProvider: 'gmail',
  emailPattern: 'alerts@chase.com',
  isActive: true,
  createdAt: DateTime(2025, 1, 1),
  updatedAt: DateTime(2025, 1, 1),
);

final testSenders = [
  testSender,
  Sender(
    id: 'sender-2',
    userId: 'user-123',
    providerName: 'Barclays',
    emailProvider: 'gmail',
    emailPattern: 'noreply@barclays.co.uk',
    isActive: false,
    createdAt: DateTime(2025, 1, 1),
    updatedAt: DateTime(2025, 1, 1),
  ),
];
