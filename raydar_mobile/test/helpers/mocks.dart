import 'package:decimal/decimal.dart';
import 'package:google_sign_in/google_sign_in.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/analytics/activation_tracker.dart';
import 'package:raydar_mobile/core/analytics/analytics_service.dart';
import 'package:raydar_mobile/core/billing/billing.dart';
import 'package:raydar_mobile/core/conversion/conversion.dart';
import 'package:raydar_mobile/core/data/country_catalog.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/core/models/email_provider.dart';
import 'package:raydar_mobile/core/models/models.dart';
import 'package:raydar_mobile/core/notifications/notifications.dart';
import 'package:bloc_test/bloc_test.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/auth/data/auth_repository.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_cubit.dart';
import 'package:raydar_mobile/features/lock/cubit/lock_state.dart';
import 'package:raydar_mobile/features/lock/data/lock_repository.dart';
import 'package:raydar_mobile/features/lock/services/biometric_service.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:raydar_mobile/features/senders/data/discovery_cache_store.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';
import 'package:raydar_mobile/features/senders/data/template_submission_repository.dart';
import 'package:raydar_mobile/features/budget/data/budget_repository.dart';
import 'package:raydar_mobile/features/dashboard/data/dashboard_repository.dart';
import 'package:raydar_mobile/features/settings/data/account_repository.dart';
import 'package:raydar_mobile/features/settings/data/settings_repository.dart';
import 'package:raydar_mobile/features/auth/data/social_auth_service.dart';
import 'package:raydar_mobile/features/transaction_review/data/transaction_review_repository.dart';
import 'package:raydar_mobile/features/transactions/data/transaction_repository.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';

class MockAppEventBus extends Mock implements AppEventBus {}

class MockAuthRepository extends Mock implements AuthRepository {}

class MockCountryCatalog extends Mock implements CountryCatalog {}

class MockJobRepository extends Mock implements JobRepository {}

class MockJobPoller extends Mock implements JobPoller {}

class MockAuthCubit extends Mock implements AuthCubit {}

class MockNotificationService extends Mock implements NotificationService {}

class MockSocialAuthService extends Mock implements SocialAuthService {}

class MockGoogleSignIn extends Mock implements GoogleSignIn {}

class MockGoogleSignInAccount extends Mock implements GoogleSignInAccount {}

class MockSenderRepository extends Mock implements SenderRepository {}

class MockDiscoveryCacheStore extends Mock implements DiscoveryCacheStore {}

class MockAccountRepository extends Mock implements AccountRepository {}

class MockTemplateSubmissionRepository extends Mock
    implements TemplateSubmissionRepository {}

class MockOnboardingRepository extends Mock implements OnboardingRepository {}

class MockSettingsRepository extends Mock implements SettingsRepository {}

class MockDashboardRepository extends Mock implements DashboardRepository {}

class MockBudgetRepository extends Mock implements BudgetRepository {}

class MockTransactionRepository extends Mock implements TransactionRepository {}

class MockTransactionReviewRepository extends Mock
    implements TransactionReviewRepository {}

class MockLockRepository extends Mock implements LockRepository {}

class MockBiometricService extends Mock implements BiometricService {}

class MockLockCubit extends MockCubit<LockState> implements LockCubit {}

class MockBillingRepository extends Mock implements BillingRepository {}

class MockBillingService extends Mock implements BillingService {}

class MockConversionEventBus extends Mock implements ConversionEventBus {}

class MockAnalyticsService extends Mock implements AnalyticsService {}

class MockActivationTracker extends Mock implements ActivationTracker {}

/// Reusable Plus entitlement fixture (active paid subscription).
final testPlusEntitlement = PlusEntitlement(
  hasPlus: true,
  source: 'paid',
  status: 'active',
  expiresAt: DateTime(2026, 12, 31),
  willRenew: true,
  region: 'US',
);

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
    bankEmail: 'alerts@chase.com',
    version: 1,
    isCurrent: true,
    regions: const ['us'],
    createdAt: DateTime(2025, 1, 1),
  ),
  SenderTemplate(
    id: 'tmpl-2',
    providerName: 'Barclays',
    bankEmail: 'noreply@barclays.co.uk',
    version: 1,
    isCurrent: true,
    regions: const ['gb'],
    createdAt: DateTime(2025, 1, 1),
  ),
  SenderTemplate(
    id: 'tmpl-3',
    providerName: 'Access Bank',
    bankEmail: 'alerts@accessbank.com',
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

/// Reusable test fixtures for settings-related tests.
const testCurrencies = [
  Currency(code: 'USD', name: 'US Dollar', symbol: '\$', decimalPlaces: 2),
  Currency(code: 'EUR', name: 'Euro', symbol: '€', decimalPlaces: 2),
  Currency(
    code: 'KES',
    name: 'Kenyan Shilling',
    symbol: 'KSh',
    decimalPlaces: 2,
  ),
];

const testUserSettings = UserSettings(
  timezone: 'UTC',
  dateFormat: 'yyyy-MM-dd',
  baseCurrency: 'USD',
  notificationPreferences: NotificationPreferences(),
);

const testUpdatedSettings = UserSettings(
  timezone: 'America/New_York',
  dateFormat: 'MM/dd/yyyy',
  baseCurrency: 'EUR',
  notificationPreferences: NotificationPreferences(
    channels: {
      'large_transaction': ChannelPrefs(push: true, email: true),
      'monthly_spending': ChannelPrefs(push: true, email: true),
      'review_needed': ChannelPrefs(push: true, email: true),
    },
    thresholds: NotificationThresholds(
      largeTransactionThreshold: 200,
      monthlySpendingLimit: 5000,
    ),
  ),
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

/// Reusable test fixtures for dashboard-related tests.
final testTransactions = [
  Transaction(
    id: 'txn-1',
    merchantName: 'Starbucks Coffee',
    category: 'Food & Drink',
    amount: Decimal.parse('5.45'),
    originalCurrency: 'USD',
    confidenceScore: 0.95,
    transactionDate: DateTime.now(),
    reviewStatus: 'approved',
  ),
  Transaction(
    id: 'txn-2',
    merchantName: 'Apple Store',
    category: 'Shopping',
    amount: Decimal.parse('199.00'),
    originalCurrency: 'USD',
    confidenceScore: 0.62,
    transactionDate: DateTime.now().subtract(const Duration(days: 1)),
    reviewStatus: 'approved',
  ),
];

final testCategoryBreakdown = [
  CategoryBreakdown(
    category: 'Food & Drink',
    amount: Decimal.parse('420.50'),
    percentage: 45,
    currency: 'USD',
    currencySymbol: '\$',
  ),
  CategoryBreakdown(
    category: 'Shopping',
    amount: Decimal.parse('311.42'),
    percentage: 33,
    currency: 'USD',
    currencySymbol: '\$',
  ),
  CategoryBreakdown(
    category: 'Transport',
    amount: Decimal.parse('205.75'),
    percentage: 22,
    currency: 'USD',
    currencySymbol: '\$',
  ),
];

final testDashboardOverview = DashboardOverview(
  currentMonthSpending: MonthSpending(
    total: Decimal.parse('937.67'),
    currency: 'USD',
    currencySymbol: '\$',
  ),
  previousMonthSpending: MonthSpending(
    total: Decimal.parse('1112.21'),
    currency: 'USD',
    currencySymbol: '\$',
  ),
  monthOverMonthChangePercent: -15.7,
  categoryBreakdown: testCategoryBreakdown,
  recentTransactions: testTransactions,
);

/// A fully-populated transaction for detail screen tests.
final testTransactionDetail = Transaction(
  id: 'txn-detail-1',
  merchantName: 'KFC Westlands',
  rawMerchantName: 'KFC* 39201 WESTLANDS RD',
  category: 'Food & Drink',
  subcategory: 'Dining Out',
  amount: Decimal.parse('5000.00'),
  originalCurrency: 'KES',
  convertedAmount: Decimal.parse('38.50'),
  convertedCurrency: 'USD',
  currencySymbol: 'KES',
  exchangeRate: 129.87,
  confidenceScore: 0.94,
  transactionDate: DateTime(2023, 10, 24, 19, 42),
  reviewStatus: 'pending',
  description: 'Dinner with client team',
  paymentMethod: 'credit',
  transactionType: 'debit',
  isRecurring: false,
  parsingMethod: 'template',
);

const testCategories = [
  TransactionCategory(id: 'cat-1', name: 'Food & Drink'),
  TransactionCategory(id: 'cat-2', name: 'Shopping'),
  TransactionCategory(id: 'cat-3', name: 'Transport'),
];

final testTransactionPage = TransactionPage(
  transactions: testTransactions,
  cursor: 'cursor-abc',
  hasMore: true,
  limit: 50,
  total: 100,
);

final testTransactionPageLast = TransactionPage(
  transactions: [testTransactions.first],
  cursor: null,
  hasMore: false,
  limit: 50,
  total: 1,
);

const testEmptyTransactionPage = TransactionPage(
  transactions: [],
  cursor: null,
  hasMore: false,
  limit: 50,
  total: 0,
);

/// Reusable test fixtures for email provider tests.
const testEmailProviders = [
  EmailProvider(
    code: 'google',
    name: 'Google',
    logoUrl: 'https://example.com/google.png',
    available: true,
    oauthProvider: 'gmail',
  ),
  EmailProvider(
    code: 'outlook',
    name: 'Outlook',
    logoUrl: 'https://example.com/outlook.png',
    available: true,
    oauthProvider: 'outlook',
  ),
  EmailProvider(
    code: 'yahoo',
    name: 'Yahoo',
    logoUrl: 'https://example.com/yahoo.png',
    available: false,
  ),
];

/// Reusable fixtures for template-submission tests.
const testConnectedProviders = [
  ConnectedProvider(provider: 'google', email: 'test@example.com'),
];

/// Builds a [TemplateSubmission] with sensible defaults; override per test.
TemplateSubmission buildSubmission({
  String id = 'sub-1',
  String bankName = 'Zenith Bank',
  String transactionType = 'debit',
  SubmissionStatus status = SubmissionStatus.awaitingForward,
  DateTime? tokenExpiresAt,
  List<TemplateSubmissionEmail> sampleEmails = const [],
}) {
  return TemplateSubmission(
    id: id,
    bankName: bankName,
    transactionType: transactionType,
    status: status,
    rawStatus: status.apiValue,
    token: 'RDR-AAAA-BBBB-CCCC',
    tokenExpiresAt:
        tokenExpiresAt ?? DateTime.now().add(const Duration(hours: 24)),
    submittedAt: DateTime(2025, 1, 1),
    sampleEmails: sampleEmails,
  );
}

final testRedactedEmail = TemplateSubmissionEmail(
  id: 'email-1',
  subject: 'Account Alert',
  body: 'Dear [REDACTED], your account [REDACTED] received NGN 1,200.00',
  bankEmail: '[REDACTED]@zenithbank.com',
  receivedAt: DateTime(2025, 1, 1, 9, 15),
  redactionMetadata: const RedactionMetadata(
    counts: {'email': 1, 'account_number': 1, 'name_pattern': 1},
  ),
);

final testEmptyDashboardOverview = DashboardOverview(
  currentMonthSpending: MonthSpending(
    total: Decimal.zero,
    currency: 'USD',
    currencySymbol: '\$',
  ),
  previousMonthSpending: MonthSpending(
    total: Decimal.zero,
    currency: 'USD',
    currencySymbol: '\$',
  ),
  monthOverMonthChangePercent: 0,
  categoryBreakdown: const [],
  recentTransactions: const [],
);

final testBudgetOverview = BudgetOverview(
  status: BudgetStatus.onTrack,
  paceRatio: 0.87,
  expectedMtd: MoneyAmount(
    amount: Decimal.parse('1234.56'),
    currency: 'USD',
    display: r'$1,234.56',
  ),
  actualMtd: MoneyAmount(
    amount: Decimal.parse('1080.00'),
    currency: 'USD',
    display: r'$1,080.00',
  ),
  daysLeft: 12,
  currency: 'USD',
  baselineAvailable: true,
  series: const [BudgetSeriesPoint(day: 1, actual: null, expected: null)],
);
