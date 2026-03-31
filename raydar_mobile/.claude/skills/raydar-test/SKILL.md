---
name: raydar-test
description: Raydar's testing patterns for the Flutter app. Use this skill whenever the user asks to write tests, add test coverage, test a cubit, test a model, test a utility, or when you've just created a new cubit/model/utility and need to add tests. Also trigger when the user mentions "test", "spec", "coverage", "mock", or "bloc_test" in the context of the raydar_mobile codebase.
---

# Raydar Testing — Patterns & Conventions

This skill defines how to write tests in the raydar_mobile Flutter app. The app uses **Cubit** (from flutter_bloc) for state management, **mocktail** for mocking, and **bloc_test** for cubit testing.

---

## 1. Test Stack

| Package | Purpose |
|---------|---------|
| `flutter_test` | Core test framework, `expect`, `group`, `test` |
| `bloc_test` | `blocTest<C, S>()` helper for cubit state assertions |
| `mocktail` | Mocking without codegen — `Mock`, `when`, `verify`, `any` |

All three are already in `dev_dependencies`. No code generation step needed.

---

## 2. Test Directory Structure

Tests mirror the `lib/` structure:

```
test/
  helpers/
    mocks.dart              # Shared mock classes + test fixtures
  core/
    models/
      user_test.dart
      auth_token_test.dart
    utils/
      validators_test.dart
  features/
    auth/
      cubit/
        login_cubit_test.dart
        signup_cubit_test.dart
      models/
        auth_response_test.dart
```

When adding tests for a new file at `lib/features/foo/cubit/foo_cubit.dart`, create the test at `test/features/foo/cubit/foo_cubit_test.dart`.

---

## 3. Shared Mocks (`test/helpers/mocks.dart`)

All mock classes and reusable test fixtures live here. When a new dependency needs mocking, add it to this file — not inline in individual test files.

```dart
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';

class MockAuthRepository extends Mock implements AuthRepository {}
```

The file also contains a `testUser` constant for use across auth-related tests. Follow this pattern: when a domain model is needed repeatedly across tests, add a `const testXxx` fixture to `mocks.dart`.

---

## 4. Cubit Test Pattern

This is the most common test type. Every cubit gets its own test file following this structure:

### File Skeleton

```dart
import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
// Import the cubit, its state, and any exception types
// Import shared mocks

void main() {
  // 1. Declare mock dependencies as `late` variables
  late MockAuthRepository repository;
  late MockAuthCubit authCubit;

  // 2. Instantiate fresh mocks before each test
  setUp(() {
    repository = MockAuthRepository();
    authCubit = MockAuthCubit();
  });

  // 3. Factory function for the cubit under test
  LoginCubit buildCubit() => LoginCubit(
    repository: repository,
    authCubit: authCubit,
  );

  group('LoginCubit', () {
    // 4. Always test initial state first
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, LoginStatus.initial);
      expect(cubit.state.email, '');
    });

    // 5. Group related tests by method name
    group('login', () {
      // Tests go here...
    });
  });
}
```

### Key rules:
- Create mocks in `setUp`, never as class fields or in `setUpAll`
- Use a `buildCubit()` factory — keeps test declarations clean
- Group by the method being tested: `group('login', () { ... })`
- Always start with an `'initial state is correct'` test

### blocTest Parameters

```dart
blocTest<LoginCubit, LoginState>(
  'emits [loading, success] on valid login',

  // setUp: configure mocks BEFORE the cubit is built
  setUp: () {
    when(
      () => repository.login(
        email: any(named: 'email'),
        password: any(named: 'password'),
      ),
    ).thenAnswer((_) async => testUser);
  },

  // build: create the cubit (called after setUp)
  build: buildCubit,

  // seed: set initial state (useful for testing from a non-default state)
  seed: () => const LoginState(
    email: 'test@example.com',
    password: 'secret123',
  ),

  // act: trigger the method under test
  act: (cubit) => cubit.login(),

  // expect: the sequence of states emitted (in order)
  expect: () => [
    isA<LoginState>().having(
      (s) => s.status, 'status', LoginStatus.loading,
    ),
    isA<LoginState>().having(
      (s) => s.status, 'status', LoginStatus.success,
    ),
  ],

  // verify: check side effects on mocks (optional)
  verify: (_) {
    verify(() => authCubit.onAuthenticated(testUser)).called(1);
  },
);
```

### State Assertions

Use `isA<State>().having()` for targeted checks. Chain `.having()` when checking multiple fields:

```dart
isA<LoginState>()
    .having((s) => s.status, 'status', LoginStatus.failure)
    .having((s) => s.errorMessage, 'errorMessage', 'Email is required.')
```

The second argument to `.having()` is a label for the error message — use the field name.

---

## 5. What to Test on a Cubit

For every cubit, cover these categories:

### Field-change methods
Each `xxxChanged(value)` method should emit the updated field and reset status to `initial`:

```dart
blocTest<LoginCubit, LoginState>(
  'updates email and resets status',
  build: buildCubit,
  act: (cubit) => cubit.emailChanged('test@example.com'),
  expect: () => [
    isA<LoginState>()
        .having((s) => s.email, 'email', 'test@example.com')
        .having((s) => s.status, 'status', LoginStatus.initial),
  ],
);
```

### Toggle methods
Test that boolean flags flip:

```dart
blocTest<LoginCubit, LoginState>(
  'flips obscurePassword',
  build: buildCubit,
  act: (cubit) => cubit.togglePasswordVisibility(),
  expect: () => [
    isA<LoginState>().having(
      (s) => s.obscurePassword, 'obscurePassword', isFalse,
    ),
  ],
);
```

### Validation failures
Use `seed` to set form state, then call the submit method. Each validation rule gets its own test:

```dart
blocTest<LoginCubit, LoginState>(
  'emits failure when email is empty',
  build: buildCubit,
  seed: () => const LoginState(password: 'secret123'),
  act: (cubit) => cubit.login(),
  expect: () => [
    isA<LoginState>()
        .having((s) => s.status, 'status', LoginStatus.failure)
        .having((s) => s.errorMessage, 'errorMessage', 'Email is required.'),
  ],
);
```

### Happy path (API success)
Mock the repository, seed valid form state, verify the state sequence and side effects:

```dart
blocTest<LoginCubit, LoginState>(
  'emits [loading, success] on valid login',
  setUp: () {
    when(() => repository.login(
      email: any(named: 'email'),
      password: any(named: 'password'),
    )).thenAnswer((_) async => testUser);
  },
  build: buildCubit,
  seed: () => const LoginState(
    email: 'test@example.com', password: 'secret123',
  ),
  act: (cubit) => cubit.login(),
  expect: () => [
    isA<LoginState>().having((s) => s.status, 'status', LoginStatus.loading),
    isA<LoginState>().having((s) => s.status, 'status', LoginStatus.success),
  ],
  verify: (_) {
    verify(() => authCubit.onAuthenticated(testUser)).called(1);
  },
);
```

### Sad path (API failure)
Throw the appropriate exception from the mock:

```dart
setUp: () {
  when(() => repository.login(
    email: any(named: 'email'),
    password: any(named: 'password'),
  )).thenThrow(
    const ApiException(code: '401', message: 'Invalid email or password'),
  );
},
```

Note: `ApiException.code` is a `String`, not an `int`.

### Social login flows (Google)
Test three paths: user cancels (`signIn()` returns null), no auth code (`serverAuthCode` is null), and success:

```dart
setUp: () {
  final account = MockGoogleSignInAccount();
  when(() => account.serverAuthCode).thenReturn('auth-code-123');
  when(() => googleSignIn.signIn()).thenAnswer((_) async => account);
  when(() => repository.socialLogin(
    provider: any(named: 'provider'),
    code: any(named: 'code'),
  )).thenAnswer((_) async => testUser);
},
```

---

## 6. Model Test Pattern

Model tests verify JSON deserialization. They're simple and don't need mocking.

```dart
import 'package:flutter_test/flutter_test.dart';
import 'package:raydar_mobile/core/models/user.dart';

void main() {
  group('User.fromJson', () {
    test('parses valid JSON', () {
      final json = {
        'id': 'u-1',
        'email': 'test@example.com',
        'provider': 'google',
        'email_verified': true,
        'notification_topic': 'topic-abc',
      };

      final user = User.fromJson(json);

      expect(user.id, 'u-1');
      expect(user.email, 'test@example.com');
    });
  });
}
```

For models with nested objects (like `AuthResponse` containing `User` and `AuthToken`), test the full JSON structure in one test — verify fields from both the parent and child models.

---

## 7. Utility Test Pattern

Pure functions like validators need no mocking. Test valid inputs, invalid inputs, and edge cases:

```dart
group('Validators.isValidEmail', () {
  test('returns true for valid emails', () {
    expect(Validators.isValidEmail('user@example.com'), isTrue);
  });

  test('returns false for empty string', () {
    expect(Validators.isValidEmail(''), isFalse);
  });

  test('returns false when missing @', () {
    expect(Validators.isValidEmail('userexample.com'), isFalse);
  });
});
```

---

## 8. Import Conventions

Always use package imports in tests, matching the app convention:

```dart
import 'package:raydar_mobile/features/auth/cubit/login_cubit.dart';
```

For shared mocks, use a relative import since they're within the test directory:

```dart
import '../../../helpers/mocks.dart';
```

---

## 9. Mocking Cheat Sheet

### Return a value
```dart
when(() => repository.login(
  email: any(named: 'email'),
  password: any(named: 'password'),
)).thenAnswer((_) async => testUser);
```

### Return void
```dart
when(() => repository.signup(
  email: any(named: 'email'),
  password: any(named: 'password'),
)).thenAnswer((_) async {});
```

### Throw an exception
```dart
when(() => repository.login(
  email: any(named: 'email'),
  password: any(named: 'password'),
)).thenThrow(
  const ApiException(code: '401', message: 'Unauthorized'),
);
```

### Verify a call happened
```dart
verify(() => authCubit.onAuthenticated(testUser)).called(1);
```

### Match any named parameter
```dart
any(named: 'email')   // matches any value for the `email` parameter
```

---

## 10. Running Tests

```bash
# All tests
flutter test

# Single file
flutter test test/features/auth/cubit/login_cubit_test.dart

# With coverage
flutter test --coverage
```

Tests also run via pre-commit hook (`flutter-test` in `.pre-commit-config.yaml`) and in CI (`mobile-ci.yaml` → `test` job).

---

## 11. Checklist for Adding Tests

When writing tests for a new feature:

- [ ] Create test file mirroring the `lib/` path under `test/`
- [ ] Add any new mock classes to `test/helpers/mocks.dart`
- [ ] Add test fixtures (reusable model instances) to `mocks.dart` if needed
- [ ] For cubits: initial state, field changes, toggles, validation, happy path, sad path
- [ ] For models: `fromJson` with valid data, edge cases for optional/boolean fields
- [ ] For utilities: valid inputs, invalid inputs, boundary cases
- [ ] Use `package:raydar_mobile/` imports for app code
- [ ] `ApiException.code` is a `String` — use `'401'` not `401`
- [ ] Run `flutter test` to verify all pass
