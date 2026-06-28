import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/models/user.dart';
import 'package:raydar_mobile/core/storage/secure_storage_service.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';

class _MockStorage extends Mock implements SecureStorageService {}

class _MockDio extends Mock implements Dio {}

// Helpers -------------------------------------------------------------------

Map<String, dynamic> _buildAuthJson({String? createdAt}) => {
  'user': {
    'id': 'u-1',
    'email': 'test@example.com',
    'provider': 'email',
    'email_verified': true,
    'onboarding_complete': false,
    'notification_topic': 'topic-abc',
    'created_at': createdAt,
  },
  'token': {
    'access_token': 'access-abc',
    'refresh_token': 'refresh-xyz',
    'expires_at': 1700000000,
    'token_type': 'Bearer',
  },
};

void _stubSaveUserInfo(_MockStorage storage) {
  when(
    () => storage.saveUserInfo(
      userId: any(named: 'userId'),
      name: any(named: 'name'),
      email: any(named: 'email'),
      provider: any(named: 'provider'),
      emailVerified: any(named: 'emailVerified'),
      onboardingComplete: any(named: 'onboardingComplete'),
      hasPassword: any(named: 'hasPassword'),
      notificationTopic: any(named: 'notificationTopic'),
      createdAt: any(named: 'createdAt'),
    ),
  ).thenAnswer((_) async {});
}

void _stubSaveTokens(_MockStorage storage) {
  when(
    () => storage.saveTokens(
      accessToken: any(named: 'accessToken'),
      refreshToken: any(named: 'refreshToken'),
    ),
  ).thenAnswer((_) async {});
}

// ---------------------------------------------------------------------------

void main() {
  late _MockStorage storage;
  late _MockDio dio;
  late AuthRepository repository;

  setUp(() {
    storage = _MockStorage();
    dio = _MockDio();
    repository = AuthRepository(dio: dio, storage: storage);
  });

  group('AuthRepository.getStoredUser', () {
    void stubStoredFields({String? createdAt}) {
      when(() => storage.getUserId()).thenAnswer((_) async => 'u-1');
      when(() => storage.getUserName()).thenAnswer((_) async => 'John Doe');
      when(
        () => storage.getUserEmail(),
      ).thenAnswer((_) async => 'test@example.com');
      when(() => storage.getUserProvider()).thenAnswer((_) async => 'email');
      when(() => storage.getEmailVerified()).thenAnswer((_) async => true);
      when(() => storage.getHasPassword()).thenAnswer((_) async => false);
      when(
        () => storage.getOnboardingComplete(),
      ).thenAnswer((_) async => false);
      when(
        () => storage.getNotificationTopic(),
      ).thenAnswer((_) async => 'topic-abc');
      when(() => storage.getUserCreatedAt()).thenAnswer((_) async => createdAt);
    }

    test('returns User with createdAt when stored', () async {
      const iso = '2023-01-15T12:00:00.000Z';
      stubStoredFields(createdAt: iso);

      final user = await repository.getStoredUser();

      expect(user, isNotNull);
      expect(user!.createdAt, DateTime.utc(2023, 1, 15, 12, 0, 0));
    });

    test('returns User with null createdAt when not stored', () async {
      stubStoredFields();

      final user = await repository.getStoredUser();

      expect(user, isNotNull);
      expect(user!.createdAt, isNull);
    });

    test('returns null when required fields are missing', () async {
      when(() => storage.getUserId()).thenAnswer((_) async => null);
      when(() => storage.getUserName()).thenAnswer((_) async => null);
      when(() => storage.getUserEmail()).thenAnswer((_) async => null);
      when(() => storage.getUserProvider()).thenAnswer((_) async => null);
      when(() => storage.getEmailVerified()).thenAnswer((_) async => false);
      when(
        () => storage.getOnboardingComplete(),
      ).thenAnswer((_) async => false);
      when(() => storage.getHasPassword()).thenAnswer((_) async => false);
      when(() => storage.getNotificationTopic()).thenAnswer((_) async => null);
      when(() => storage.getUserCreatedAt()).thenAnswer((_) async => null);

      final user = await repository.getStoredUser();

      expect(user, isNull);
    });
  });

  group('AuthRepository createdAt persistence', () {
    test(
      'saveUserInfo is called with createdAt ISO string when present',
      () async {
        _stubSaveTokens(storage);
        _stubSaveUserInfo(storage);

        final user = User.fromJson(
          _buildAuthJson(createdAt: '2023-01-15T12:00:00.000Z')['user']
              as Map<String, dynamic>,
        );

        await storage.saveUserInfo(
          userId: user.id,
          name: user.name,
          email: user.email,
          provider: user.provider,
          emailVerified: user.emailVerified,
          onboardingComplete: user.onboardingComplete,
          hasPassword: user.hasPassword,
          notificationTopic: user.notificationTopic,
          createdAt: user.createdAt?.toIso8601String(),
        );

        final captured = verify(
          () => storage.saveUserInfo(
            userId: any(named: 'userId'),
            name: any(named: 'name'),
            email: any(named: 'email'),
            provider: any(named: 'provider'),
            emailVerified: any(named: 'emailVerified'),
            onboardingComplete: any(named: 'onboardingComplete'),
            hasPassword: any(named: 'hasPassword'),
            notificationTopic: any(named: 'notificationTopic'),
            createdAt: captureAny(named: 'createdAt'),
          ),
        ).captured;

        expect(captured.last, '2023-01-15T12:00:00.000Z');
      },
    );

    test(
      'saveUserInfo is called with null createdAt when backend omits it',
      () async {
        _stubSaveTokens(storage);
        _stubSaveUserInfo(storage);

        final user = User.fromJson(
          _buildAuthJson()['user'] as Map<String, dynamic>,
        );

        await storage.saveUserInfo(
          userId: user.id,
          name: user.name,
          email: user.email,
          provider: user.provider,
          emailVerified: user.emailVerified,
          onboardingComplete: user.onboardingComplete,
          hasPassword: user.hasPassword,
          notificationTopic: user.notificationTopic,
          createdAt: user.createdAt?.toIso8601String(),
        );

        final captured = verify(
          () => storage.saveUserInfo(
            userId: any(named: 'userId'),
            name: any(named: 'name'),
            email: any(named: 'email'),
            provider: any(named: 'provider'),
            emailVerified: any(named: 'emailVerified'),
            onboardingComplete: any(named: 'onboardingComplete'),
            hasPassword: any(named: 'hasPassword'),
            notificationTopic: any(named: 'notificationTopic'),
            createdAt: captureAny(named: 'createdAt'),
          ),
        ).captured;

        expect(captured.last, isNull);
      },
    );
  });
}
