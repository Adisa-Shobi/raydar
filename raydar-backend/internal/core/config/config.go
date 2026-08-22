package config

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	env "github.com/caarlos0/env/v11"
)

type Config struct {
	Server            ServerConfig
	Database          DatabaseConfig
	Redis             RedisConfig
	RateLimit         RateLimitConfig
	OAuth             OAuthConfig
	Providers         ProviderConfig
	Gmail             GmailConfig
	Ingestion         IngestionConfig
	Auth              AuthConfig
	OpenAI            OpenAIConfig
	OpenExchangeRates OpenExchangeRatesConfig
	FCM               FCMConfig
	ExchangeRateCache ExchangeRateCacheConfig
	Resend            ResendConfig
	MailerSenders     MailerSendersConfig
	FeatureFlags      FeatureFlagsConfig
	RevenueCat        RevenueCatConfig
	MLWorker          MLWorkerConfig
}

type MLWorkerConfig struct {
	URL         string        `env:"ML_WORKER_URL"`
	SecretToken string        `env:"ML_WORKER_SECRET_TOKEN"`
	Timeout     time.Duration `env:"ML_WORKER_TIMEOUT" envDefault:"60s"`
	// JobConcurrency bounds in-flight requests to ml-worker across every
	// caller in the process (asynq jobs, sweep/fallback tickers, etc.).
	// ml-worker serializes inference behind a single lock in one process, so
	// this must stay low; raise only once ml-worker can run inference in
	// parallel.
	JobConcurrency int64 `env:"ML_WORKER_JOB_CONCURRENCY" envDefault:"4"`
}

type FeatureFlagsConfig struct {
	APIHost        string        `env:"GROWTHBOOK_API_HOST"        envDefault:"https://cdn.growthbook.io"`
	ClientKey      string        `env:"GROWTHBOOK_CLIENT_KEY"`
	EnableSSE      bool          `env:"GROWTHBOOK_ENABLE_SSE"      envDefault:"true"`
	InitTimeout    time.Duration `env:"GROWTHBOOK_INIT_TIMEOUT"    envDefault:"10s"`
	UserIDSecret   string        `env:"GROWTHBOOK_USER_ID_SECRET"`
	OverrideString string        `env:"FEATURE_FLAGS_OVERRIDE"`
}

// RevenueCatConfig drives the Plus subscription plumbing (#198). WebhookAuthHeader
// is RC's only webhook auth (no body HMAC); SecretAPIKey is the v1 REST key used
// to re-sync entitlement state, which is the source of truth.
type RevenueCatConfig struct {
	WebhookAuthHeader   string        `env:"REVENUECAT_WEBHOOK_AUTH"`
	SecretAPIKey        string        `env:"REVENUECAT_SECRET_API_KEY"`
	APIBaseURL          string        `env:"REVENUECAT_API_BASE"          envDefault:"https://api.revenuecat.com/v1"`
	PlusEntitlementID   string        `env:"REVENUECAT_PLUS_ENTITLEMENT"  envDefault:"plus"`
	ExpectedEnvironment string        `env:"REVENUECAT_ENV"               envDefault:"PRODUCTION"`
	WorkerInterval      time.Duration `env:"REVENUECAT_WORKER_INTERVAL"   envDefault:"15s"`
	WorkerBatchSize     int           `env:"REVENUECAT_WORKER_BATCH_SIZE" envDefault:"20"`
	WorkerMaxRetries    int           `env:"REVENUECAT_WORKER_MAX_RETRIES" envDefault:"8"`
	PlusAnnualPrice     string        `env:"PLUS_ANNUAL_PRICE"             envDefault:"$29"`
	PlusMonthlyPrice    string        `env:"PLUS_MONTHLY_PRICE"            envDefault:"$3.99/mo"`
	// Card-less trial length (#201). Non-positive falls back to DefaultTrialDuration.
	PlusTrialDuration time.Duration `env:"PLUS_TRIAL_DURATION" envDefault:"720h"`
}

type IngestionConfig struct {
	Mode                         string `env:"EMAIL_INGESTION_MODE"            envDefault:"immediate"`
	SweepIntervalSeconds         int    `env:"SWEEP_INTERVAL_SECONDS"          envDefault:"120"`
	FallbackSweepIntervalSeconds int    `env:"FALLBACK_SWEEP_INTERVAL_SECONDS" envDefault:"1800"`
	WebhookAudience              string `env:"WEBHOOK_AUDIENCE"                envDefault:""`
	// SenderMaxActive caps how many senders a user can have active at once, so a
	// mis-picked non-financial sender can only ever be one of a bounded few.
	SenderMaxActive int `env:"SENDER_MAX_ACTIVE" envDefault:"10"`
}

const (
	EnvProduction  = "production"
	EnvStaging     = "staging"
	EnvDevelopment = "development"

	minSweepIntervalSeconds         = 10
	minFallbackSweepIntervalSeconds = 60
	minSenderMaxActive              = 1
)

// Validate normalises the ingestion config. Unknown modes fall back to
// "immediate", and intervals below the minimum are clamped.
func (c *IngestionConfig) Validate() {
	switch c.Mode {
	case "immediate", "sweep":
		// valid
	default:
		c.Mode = "immediate"
	}

	// sweep without a valid interval is unusable — fall back to immediate
	if c.Mode == "sweep" && c.SweepIntervalSeconds <= 0 {
		c.Mode = "immediate"
	}

	if c.SweepIntervalSeconds > 0 && c.SweepIntervalSeconds < minSweepIntervalSeconds {
		c.SweepIntervalSeconds = minSweepIntervalSeconds
	}

	// FallbackSweepIntervalSeconds == 0 means disabled; any positive value
	// below the minimum is clamped.
	if c.FallbackSweepIntervalSeconds > 0 && c.FallbackSweepIntervalSeconds < minFallbackSweepIntervalSeconds {
		c.FallbackSweepIntervalSeconds = minFallbackSweepIntervalSeconds
	}

	if c.SenderMaxActive < minSenderMaxActive {
		c.SenderMaxActive = minSenderMaxActive
	}
}

type ProviderConfig struct {
	LLM          string `env:"LLM_PROVIDER"           envDefault:"openai"`
	Extractor    string `env:"EXTRACTOR_PROVIDER"     envDefault:"mlworker"`
	ExchangeRate string `env:"EXCHANGE_RATE_PROVIDER"  envDefault:"openexchangerates"`
	Notification string `env:"NOTIFICATION_PROVIDER"   envDefault:"fcm"`
	Mailer       string `env:"MAILER_PROVIDER"         envDefault:"resend"`
}

type GmailConfig struct {
	PubSubTopic               string `env:"GMAIL_PUBSUB_TOPIC"`
	WatchRenewalIntervalHours int    `env:"WATCH_RENEWAL_INTERVAL_HOURS" envDefault:"24"`
}

type AuthConfig struct {
	JWTPrivateKey            string        `env:"AUTH_JWT_PRIVATE_KEY"`
	JWTPublicKey             string        `env:"AUTH_JWT_PUBLIC_KEY"`
	AccessTokenExpiry        time.Duration `env:"AUTH_ACCESS_TOKEN_EXPIRY"          envDefault:"15m"`
	RefreshTokenExpiry       time.Duration `env:"AUTH_REFRESH_TOKEN_EXPIRY"         envDefault:"168h"`
	PasswordPepper           string        `env:"AUTH_PASSWORD_PEPPER"`
	Argon2Memory             uint32        `env:"AUTH_ARGON2_MEMORY"                envDefault:"19456"`
	Argon2Iterations         uint32        `env:"AUTH_ARGON2_ITERATIONS"            envDefault:"2"`
	Argon2Parallelism        uint8         `env:"AUTH_ARGON2_PARALLELISM"           envDefault:"1"`
	Issuer                   string        `env:"AUTH_JWT_ISSUER"                   envDefault:"raydar"`
	Audience                 string        `env:"AUTH_JWT_AUDIENCE"                 envDefault:"raydar-api"`
	GoogleClientID           string        `env:"AUTH_GOOGLE_CLIENT_ID"`
	GoogleClientSecret       string        `env:"AUTH_GOOGLE_CLIENT_SECRET"`
	AppleClientIDs           []string      `env:"AUTH_APPLE_CLIENT_IDS"             envSeparator:","`
	AppleTeamID              string        `env:"AUTH_APPLE_TEAM_ID"`
	AppleKeyID               string        `env:"AUTH_APPLE_KEY_ID"`
	ApplePrivateKey          string        `env:"AUTH_APPLE_PRIVATE_KEY"`
	GoogleRedirectURL        string        `env:"AUTH_GOOGLE_REDIRECT_URL"`
	AppleRedirectURL         string        `env:"AUTH_APPLE_REDIRECT_URL"`
	TimingFloor              time.Duration `env:"AUTH_TIMING_FLOOR"                 envDefault:"200ms"`
	PasswordResetTokenExpiry time.Duration `env:"AUTH_PASSWORD_RESET_TOKEN_EXPIRY"  envDefault:"5m"`
}

type OpenAIConfig struct {
	APIKey string `env:"OPENAI_API_KEY"`
	Model  string `env:"OPENAI_MODEL" envDefault:"gpt-4o"`
}

type OpenExchangeRatesConfig struct {
	AppID   string `env:"OPENEXCHANGERATES_APP_ID"`
	BaseURL string `env:"OPENEXCHANGERATES_BASE_URL" envDefault:"https://openexchangerates.org/api"`
}

type ExchangeRateCacheConfig struct {
	TTL time.Duration `env:"EXCHANGE_RATE_CACHE_TTL" envDefault:"24h"`
}

type FCMConfig struct {
	JSONCreds string `env:"FCM_CREDENTIALS_B64"`
}

type MailerSendersConfig struct {
	Accounts string `env:"MAILER_FROM_ACCOUNTS" envDefault:"Raydar Security <accounts@hello.raydarhq.com>"`
	Team     string `env:"MAILER_FROM_TEAM"     envDefault:"Shobi from Raydar <team@hello.raydarhq.com>"`
	Updates  string `env:"MAILER_FROM_UPDATES"  envDefault:"Raydar Updates <updates@hello.raydarhq.com>"`
}

type ResendConfig struct {
	APIKey string `env:"RESEND_API_KEY"`
}

type ServerConfig struct {
	Port                   int      `env:"PORT"                envDefault:"8080"`
	BaseURL                string   `env:"BASE_URL"            envDefault:"http://localhost:8080"`
	Environment            string   `env:"ENVIRONMENT"         envDefault:"development"`
	LogLevel               string   `env:"LOG_LEVEL"           envDefault:"info"`
	AllowedOrigins         string   `env:"CORS_ALLOWED_ORIGINS" envDefault:"https://admin.raydarhq.com"`
	FrontendURL            string   `env:"FRONTEND_URL"        envDefault:"https://raydarhq.com"`
	DeepLinkDomain         string   `env:"DEEP_LINK_DOMAIN"    envDefault:"link.raydarhq.com"`
	AndroidCertFingerprint string   `env:"ANDROID_CERT_FINGERPRINT"  envDefault:"SHA256_CERT_FINGERPRINT_NOT_SET"`
	IOSAppBundleIDs        []string `env:"IOS_APP_BUNDLE_IDS"        envDefault:"com.raydar.raydarMobile" envSeparator:","`
	AndroidPackageNames    []string `env:"ANDROID_PACKAGE_NAMES"     envDefault:"com.raydar.raydar_mobile" envSeparator:","`
	CFOriginToken          string   `env:"CF_ORIGIN_TOKEN"`
}

type DatabaseConfig struct {
	URL         string `env:"DATABASE_URL,required"`
	AutoMigrate bool   `env:"DATABASE_AUTO_MIGRATE" envDefault:"true"`

	// Pool sizing. Defaults sized for a single instance against a modestly
	// provisioned Postgres; multiply MaxConns by instance count and compare
	// against Postgres max_connections when scaling out.
	MaxConns          int32         `env:"DATABASE_MAX_CONNS" envDefault:"25"`
	MinConns          int32         `env:"DATABASE_MIN_CONNS" envDefault:"5"`
	MaxConnLifetime   time.Duration `env:"DATABASE_MAX_CONN_LIFETIME" envDefault:"30m"`
	MaxConnIdleTime   time.Duration `env:"DATABASE_MAX_CONN_IDLE_TIME" envDefault:"5m"`
	// AcquireTimeout bounds how long a request waits for a pool connection
	// (used to open the RLS transaction) before failing fast with a 503
	// instead of queuing indefinitely.
	AcquireTimeout time.Duration `env:"DATABASE_ACQUIRE_TIMEOUT" envDefault:"5s"`
}

type RedisConfig struct {
	URL string `env:"REDIS_URL,required"`
}

type RateLimitConfig struct {
	AuthLimit           int64         `env:"RATE_LIMIT_AUTH_LIMIT"           envDefault:"10"`
	AuthWindow          time.Duration `env:"RATE_LIMIT_AUTH_WINDOW"          envDefault:"1m"`
	DeletionLimit       int64         `env:"RATE_LIMIT_DELETION_LIMIT"       envDefault:"5"`
	DeletionWindow      time.Duration `env:"RATE_LIMIT_DELETION_WINDOW"      envDefault:"1h"`
	PasswordResetLimit  int64         `env:"RATE_LIMIT_PASSWORD_RESET_LIMIT" envDefault:"3"`
	PasswordResetWindow time.Duration `env:"RATE_LIMIT_PASSWORD_RESET_WINDOW" envDefault:"15m"`
	ScanLimit           int64         `env:"RATE_LIMIT_SCAN_LIMIT"           envDefault:"2"`
	ScanWindow          time.Duration `env:"RATE_LIMIT_SCAN_WINDOW"          envDefault:"15m"`
}

type OAuthConfig struct {
	EncryptionKey string `env:"OAUTH_ENCRYPTION_KEY"`
}

func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	// Replace literal "\n" with actual newlines for easier multiline env var support for all
	cfg.Auth.JWTPrivateKey = strings.ReplaceAll(cfg.Auth.JWTPrivateKey, `\n`, "\n")
	cfg.Auth.JWTPublicKey = strings.ReplaceAll(cfg.Auth.JWTPublicKey, `\n`, "\n")
	creds, err := base64.StdEncoding.DecodeString(cfg.FCM.JSONCreds)
	if err != nil {
		return nil, err
	}
	cfg.FCM.JSONCreds = string(creds)
	cfg.Ingestion.Validate()
	if err := ValidateProductionConfig(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func ValidateProductionConfig(cfg *Config) error {
	if cfg.Server.Environment == EnvProduction && cfg.Server.CFOriginToken == "" {
		return fmt.Errorf("CF_ORIGIN_TOKEN is required in production")
	}
	return nil
}
