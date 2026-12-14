package server

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"

	"github.com/shobi/raydar-backend/internal/core/crypto"
	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/core/logging"
	"github.com/shobi/raydar-backend/internal/domain"
	adminHandler "github.com/shobi/raydar-backend/internal/handler/admin"
	authHandler "github.com/shobi/raydar-backend/internal/handler/auth"
	billingHandler "github.com/shobi/raydar-backend/internal/handler/billing"
	budgetHandler "github.com/shobi/raydar-backend/internal/handler/budget"
	categoryHandler "github.com/shobi/raydar-backend/internal/handler/category"
	currencyHandler "github.com/shobi/raydar-backend/internal/handler/currency"
	dashboardHandler "github.com/shobi/raydar-backend/internal/handler/dashboard"
	notificationHandler "github.com/shobi/raydar-backend/internal/handler/notification"
	oauthHandler "github.com/shobi/raydar-backend/internal/handler/oauth"

	"github.com/shobi/raydar-backend/internal/core/access"
	jobHandler "github.com/shobi/raydar-backend/internal/handler/job"
	onboardingHandler "github.com/shobi/raydar-backend/internal/handler/onboarding"
	scanHandler "github.com/shobi/raydar-backend/internal/handler/scan"
	senderHandler "github.com/shobi/raydar-backend/internal/handler/sender"
	templateHandler "github.com/shobi/raydar-backend/internal/handler/template"
	templatesubmissionHandler "github.com/shobi/raydar-backend/internal/handler/templatesubmission"
	transactionHandler "github.com/shobi/raydar-backend/internal/handler/transaction"
	userHandler "github.com/shobi/raydar-backend/internal/handler/user"
	webhookHandler "github.com/shobi/raydar-backend/internal/handler/webhook"
	wellknownHandler "github.com/shobi/raydar-backend/internal/handler/wellknown"
	mailerPkg "github.com/shobi/raydar-backend/internal/mailer"
	"github.com/shobi/raydar-backend/internal/middleware/originauth"
	"github.com/shobi/raydar-backend/internal/middleware/ratelimit"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/otp"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/token"
	"github.com/shobi/raydar-backend/internal/provider/extractor"
	"github.com/shobi/raydar-backend/internal/provider/mailer"
	"github.com/shobi/raydar-backend/internal/provider/revenuecat"
	adminallowlistRepo "github.com/shobi/raydar-backend/internal/repository/adminallowlist"
	billingwebhookeventRepo "github.com/shobi/raydar-backend/internal/repository/billingwebhookevent"
	categoryRepo "github.com/shobi/raydar-backend/internal/repository/category"
	currencyRepo "github.com/shobi/raydar-backend/internal/repository/currency"
	emailproviderRepo "github.com/shobi/raydar-backend/internal/repository/emailprovider"
	merchantRepo "github.com/shobi/raydar-backend/internal/repository/merchant"
	notificationRepo "github.com/shobi/raydar-backend/internal/repository/notification"
	oauthRepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	parsingfailureRepo "github.com/shobi/raydar-backend/internal/repository/parsingfailure"
	plusentitlementRepo "github.com/shobi/raydar-backend/internal/repository/plusentitlement"
	senderConfigRepo "github.com/shobi/raydar-backend/internal/repository/senderconfig"
	templateRepo "github.com/shobi/raydar-backend/internal/repository/template"
	templatesubmissionRepo "github.com/shobi/raydar-backend/internal/repository/templatesubmission"
	transactionRepo "github.com/shobi/raydar-backend/internal/repository/transaction"
	userRepo "github.com/shobi/raydar-backend/internal/repository/user"
	"github.com/shobi/raydar-backend/internal/service"

	accountpurge "github.com/shobi/raydar-backend/internal/worker/accountpurge"
	billingWorkerPkg "github.com/shobi/raydar-backend/internal/worker/billing"
	emailIngestion "github.com/shobi/raydar-backend/internal/worker/ingestion"
	"github.com/shobi/raydar-backend/internal/worker/job"
	notificationWorkerPkg "github.com/shobi/raydar-backend/internal/worker/notification"
	submissioncleanup "github.com/shobi/raydar-backend/internal/worker/submissioncleanup"
	"github.com/shobi/raydar-backend/internal/worker/weeklybrief"

	"github.com/shobi/raydar-backend/internal/middleware/pubsubauth"
)

// Server owns the Fiber app lifecycle and all domain wiring.
type Server struct {
	app                     *fiber.App
	emailSvc                *service.EmailService
	asynqServer             *asynq.Server
	asynqMux                *asynq.ServeMux
	asynqClient             *asynq.Client
	ingestionWorker         *emailIngestion.Worker
	sweepWorker             *emailIngestion.SweepWorker
	fallbackSweepWorker     *emailIngestion.FallbackSweepWorker
	billingWorker           *billingWorkerPkg.Worker
	notificationWorker      *notificationWorkerPkg.Worker
	accountPurgeWorker      *accountpurge.Worker
	submissionCleanupWorker *submissioncleanup.Worker
	weeklyBriefWorker       *weeklybrief.Worker
	config                  *Deps
	logger                  *slog.Logger
}

func New(deps Deps) (*Server, error) {
	app := newFiberApp(deps.Config.Server.Environment, deps.Config.Server.AllowedOrigins)
	app.Use(logging.Middleware(deps.Logger))
	app.Get("/health", healthHandler(deps.Pool, deps.RDB))

	// Rejects requests that didn't pass through our Cloudflare zone.
	// Cloudflare Transform Rules inject CF_ORIGIN_TOKEN as X-Raydar-Origin-Token on every forwarded request.
	app.Use(originauth.New(originauth.Config{
		Secret: deps.Config.Server.CFOriginToken,
		SkipPaths: []string{
			"/health",
			"/.well-known/apple-app-site-association",
			"/.well-known/assetlinks.json",
		},
		Logger: deps.Logger,
	}))

	wellknownHandler.NewHandler(deps.Config.Server, deps.Config.Auth.AppleTeamID).RegisterRoutes(app)

	api := app.Group("/api/v1")

	// --- Auth domain ---
	// Renderer is shared between auth emails and notification trial emails.
	// NewRenderer parses all templates; build it once and reuse.
	sharedRenderer := mailerPkg.NewRenderer(deps.Config.Server.DeepLinkDomain)

	var authH *authHandler.Handler
	var uRepo userRepo.Repository
	var uSettingsSvc *service.UserSettingsService
	var accountSvc *service.AccountService
	var accountPurgeWorker *accountpurge.Worker

	catRepo := categoryRepo.NewPgRepository(deps.Pool)
	catSvc := service.NewCategoryService(catRepo, deps.Logger)

	curRepo := currencyRepo.NewPgRepository(deps.Pool)
	curSvc := service.NewCurrencyService(curRepo, deps.Logger)

	if deps.AuthProvider != nil {
		var mailerProv mailer.MailerProvider
		if deps.MailerProviders != nil && len(deps.MailerProviders.List()) > 0 {
			mp, err := deps.MailerProviders.Get(deps.Config.Providers.Mailer)
			if err == nil {
				mailerProv = mp
			}
		}
		mailSvc := mailerPkg.NewService(mailerProv, sharedRenderer, deps.Logger, mailerPkg.Senders{
			Accounts: deps.Config.MailerSenders.Accounts,
			Team:     deps.Config.MailerSenders.Team,
			Updates:  deps.Config.MailerSenders.Updates,
		})

		authSvc := service.NewAuthService(deps.AuthProvider, mailSvc, deps.Logger)

		rl := ratelimit.NewFactory(ratelimit.NewRedisStore(deps.RDB), deps.Logger)
		cfg := deps.Config.RateLimit

		authRL := rl.Build("auth", cfg.AuthLimit, cfg.AuthWindow, ratelimit.IPKey(), false)

		// Single atomic Redis round-trip: checks IP (shared auth bucket) and
		// per-email (password-reset bucket) together. Fail-closed because a
		// Redis outage during reset is safer than allowing unlimited attempts.
		pwResetRL := rl.BuildCombined(
			ratelimit.LimiterSpec{Group: "auth", Limit: cfg.AuthLimit, Window: cfg.AuthWindow, KeyFunc: ratelimit.IPKey()},
			ratelimit.LimiterSpec{Group: "password_reset", Limit: cfg.PasswordResetLimit, Window: cfg.PasswordResetWindow, KeyFunc: ratelimit.EmailBodyKey(), FailClosed: true},
		)

		authH = authHandler.NewHandler(authSvc, deps.Logger, deps.Config.FeatureFlags.UserIDSecret, deps.Pool, deps.Config.Auth.PasswordResetTokenExpiry)
		authH.RegisterRoutes(api, pwResetRL, authRL)

		// --- User settings + account deletion ---
		uRepo = userRepo.NewPgRepository(deps.Pool)
		uSettingsSvc = service.NewUserSettingsService(uRepo, deps.Logger)

		deletionRL := rl.Build("account_deletion", cfg.DeletionLimit, cfg.DeletionWindow,
			func(c *fiber.Ctx) string { return c.Locals("user").(*domain.AuthUser).ID },
			true,
		)
		accountSvc = service.NewAccountService(
			uRepo, authSvc, mailSvc, nil, nil,
			otp.NewPgStore(deps.Pool),
			deps.Pool, deps.Logger,
		)
		accountPurgeWorker = accountpurge.NewWorker(accountSvc, deps.Logger)
		userHandler.NewHandler(uSettingsSvc, accountSvc).RegisterRoutes(api, authH.RequireAuth(), deletionRL)

		// --- Supported currencies (read-only) ---
		currencyHandler.NewHandler(curSvc).RegisterRoutes(api, authH.RequireAuth())

		// --- Transaction categories (read-only) ---
		categoryHandler.NewHandler(catSvc).RegisterRoutes(api, authH.RequireAuthOrScope(token.ScopeAdminTemplates))
	}

	// --- Extractor Service ---
	var extProv extractor.Provider
	if deps.ExtractorProviders != nil && len(deps.ExtractorProviders.List()) > 0 {
		ep, err := deps.ExtractorProviders.Get(deps.Config.Providers.Extractor)
		if err == nil {
			extProv = ep
		} else {
			deps.Logger.Warn("configured extractor provider not found; AI parsing will be disabled", "provider", deps.Config.Providers.Extractor)
		}
	} else if deps.Config.Providers.Extractor != "" {
		deps.Logger.Warn("extractor providers not configured; AI parsing will be disabled", "provider", deps.Config.Providers.Extractor)
	}

	// --- Exchange Rate Service ---
	var exchangeRateSvc *service.ExchangeRateService
	if len(deps.ExchangeRateProviders.List()) > 0 {
		erProv, err := deps.ExchangeRateProviders.Get(deps.Config.Providers.ExchangeRate)
		if err == nil {
			rateCache := service.NewInMemoryRateCache()
			exchangeRateSvc = service.NewExchangeRateService(erProv, rateCache,
				deps.Config.ExchangeRateCache.TTL, deps.Logger)
		}
	}

	// --- OAuth + Email domain ---
	var emailSvc *service.EmailService
	var asynqServer *asynq.Server
	var asynqMux *asynq.ServeMux
	var asynqClient *asynq.Client
	var ingestionSvc *emailIngestion.Service
	var ingestionWorker *emailIngestion.Worker
	var sweepWorker *emailIngestion.SweepWorker
	var fallbackSweepWorker *emailIngestion.FallbackSweepWorker
	var billingWorker *billingWorkerPkg.Worker
	var notificationWorker *notificationWorkerPkg.Worker
	var notificationSvc *service.NotificationService
	var submRepo templatesubmissionRepo.Repository
	var submissionCleanupWorker *submissioncleanup.Worker
	var txnSvc *service.TransactionService
	var weeklyBriefWorker *weeklybrief.Worker
	var oauthHandlerInst *oauthHandler.Handler
	if len(deps.OAuthProviders.List()) > 0 && deps.Config.OAuth.EncryptionKey != "" && authH != nil {
		enc, err := crypto.NewAESEncryptor(deps.Config.OAuth.EncryptionKey)
		if err != nil {
			return nil, err
		}

		repo := oauthRepo.NewPgRepository(deps.Pool)
		oauthSvc := service.NewOAuthService(deps.OAuthProviders, repo, enc, deps.Logger)

		if accountSvc != nil {
			accountSvc.WithOAuthDeps(repo, oauthSvc)
		}

		if len(deps.EmailProviders.List()) > 0 {
			emailSvc = service.NewEmailService(deps.EmailProviders, oauthSvc, repo, deps.Logger)
		}

		epRepo := emailproviderRepo.NewPgRepository(deps.Pool)
		oauthHandlerInst = oauthHandler.NewHandler(deps.Config.Server, oauthSvc, emailSvc, epRepo, deps.EmailProviders, deps.Logger)
		oauthHandlerInst.RegisterRoutes(api, authH.RequireAuth())

		// --- Template (read-only, user-facing) ---
		tplRepo := templateRepo.NewPgRepository(deps.Pool)
		tplSvc := service.NewTemplateService(tplRepo, deps.Logger)
		templateHandler.NewHandler(tplSvc).RegisterRoutes(api, authH.RequireAuth())

		// --- Template Submissions (forward-based intake) ---
		submRepo = templatesubmissionRepo.NewPgRepository(deps.Pool)
		submissionCleanupWorker = submissioncleanup.NewWorker(submRepo, deps.Pool, deps.Logger)
		redactor := service.NewHybridPIIRedactor(extProv, deps.Logger)
		submSvc := service.NewTemplateSubmissionService(submRepo, redactor, deps.Logger)
		// Template capability is needed by the user-facing coverage endpoint,
		// not just admin approval; notifSvc is wired below when enabled.
		submSvc.WithAdminDeps(tplSvc, nil)
		// Rate limiter sits behind requireAuth, so c.Locals("user") is always set.
		intentRL := ratelimit.NewFactory(ratelimit.NewRedisStore(deps.RDB), deps.Logger).Build(
			"template_submissions_intent", 10, 24*time.Hour,
			func(c *fiber.Ctx) string { return c.Locals("user").(*domain.AuthUser).ID },
			false,
		)
		submGate := featureGate(
			deps.FeatureFlags,
			featureflags.FlagSubmitNewBank,
			deps.Config.FeatureFlags.UserIDSecret,
		)
		templatesubmissionHandler.NewHandler(submSvc).
			RegisterRoutes(api, authH.RequireAuth(), submGate, intentRL)

		// --- Parsing failure service (used by ingestion pipeline + admin stats) ---
		failureRepo := parsingfailureRepo.NewPgRepository(deps.Pool)
		failureSvc := service.NewParseFailureService(failureRepo, deps.Logger)

		// --- Admin routes ---
		if deps.GoogleIDTokenVerifier != nil {
			allowlistRepo := adminallowlistRepo.NewPgRepository(deps.Pool)
			adminAuthSvc := service.NewAdminAuthService(
				deps.GoogleIDTokenVerifier, deps.AuthProvider, allowlistRepo, deps.Logger,
			)
			adminHandler.NewHandler(adminAuthSvc, tplSvc, failureSvc, submSvc).
				RegisterRoutes(api, authH.RequireScope(token.ScopeAdminTemplates))
		}

		// --- Sender configuration CRUD ---
		senderRepo := senderConfigRepo.NewPgRepository(deps.Pool)
		senderSvc := service.NewSenderService(senderRepo, deps.Logger, deps.Config.Ingestion.SenderMaxActive)
		senderHandler.NewHandler(senderSvc, tplSvc).RegisterRoutes(api, authH.RequireAuth())

		// --- Notification service + in-app inbox ---
		var spendingTracker service.SpendingTracker
		if len(deps.NotificationProviders.List()) > 0 {
			notifProv, notifErr := deps.NotificationProviders.Get(deps.Config.Providers.Notification)
			if notifErr == nil {
				spendingTracker = service.NewRedisSpendingTracker(deps.RDB)

				// Email channel reuses the configured mailer; a nil mailer makes
				// email-enabled deliveries record skipped_by_pref rather than queue.
				var notifMailer mailer.MailerProvider
				if deps.MailerProviders != nil && len(deps.MailerProviders.List()) > 0 {
					if mp, mErr := deps.MailerProviders.Get(deps.Config.Providers.Mailer); mErr == nil {
						notifMailer = mp
					}
				}

				notifRepo := notificationRepo.NewPgRepository(deps.Pool)
				var notifRenderer *mailerPkg.Renderer
				if notifMailer != nil {
					notifRenderer = sharedRenderer
				}
				notificationSvc = service.NewNotificationService(
					notifProv, notifMailer, mailerPkg.Senders{
						Accounts: deps.Config.MailerSenders.Accounts,
						Team:     deps.Config.MailerSenders.Team,
						Updates:  deps.Config.MailerSenders.Updates,
					}, notifRepo, uSettingsSvc, deps.Pool, notifRenderer, deps.Logger,
				)
				notificationHandler.NewHandler(notificationSvc).RegisterRoutes(api, authH.RequireAuth())
				// Wire notification capability into the submission service now that
				// both are initialised (submission handler was registered earlier).
				submSvc.WithAdminDeps(tplSvc, notificationSvc)
				// 0,0 → default 15s interval / batch 20 (see outbox.NewWorker).
				// WithListenNotify adds Postgres LISTEN/NOTIFY for sub-second wakeup
				// on immediate inserts; the 15s ticker remains as fallback for
				// future-dated rows that become due while the worker is idle.
				notificationWorker = notificationWorkerPkg.NewWorker(notificationSvc, 0, 0, deps.Logger, deps.Pool)
			}
		}

		// --- Transaction read endpoints ---
		txnRepo := transactionRepo.NewPgRepository(deps.Pool)
		mRepo := merchantRepo.NewPgRepository(deps.Pool)
		txnCurRepo := currencyRepo.NewPgRepository(deps.Pool)
		txnSvc = service.NewTransactionService(txnRepo, mRepo, txnCurRepo, exchangeRateSvc, uSettingsSvc, notificationSvc, spendingTracker, deps.Pool, deps.Logger)
		if notificationSvc != nil && deps.Config.Server.WeeklyBriefEnabled {
			weeklyBriefWorker = weeklybrief.NewWorker(uRepo, txnSvc, notificationSvc, deps.Logger)
		}
		transactionHandler.NewHandler(txnSvc, deps.Logger).RegisterRoutes(api, authH.RequireAuth())
		dashboardHandler.NewHandler(txnSvc, deps.Logger).RegisterRoutes(api, authH.RequireAuth())
		budgetGate := featureGate(
			deps.FeatureFlags,
			featureflags.FlagBudget,
			deps.Config.FeatureFlags.UserIDSecret,
		)
		budgetHandler.NewHandler(txnSvc, deps.Logger).
			RegisterRoutes(api, authH.RequireAuth(), budgetGate)

		if emailSvc != nil {
			// --- Email ingestion pipeline ---
			ingestionMode := deps.Config.Ingestion.Mode
			queue := emailIngestion.NewRedisQueue(deps.RDB)
			dirtyFlags := emailIngestion.NewRedisDirtyFlags(deps.RDB)
			ingestionSvc = emailIngestion.NewService(
				deps.Pool,
				deps.EmailProviders, oauthSvc,
				repo,
				senderConfigRepo.NewPgRepository(deps.Pool),
				transactionRepo.NewPgRepository(deps.Pool),
				failureRepo,
				queue, dirtyFlags, ingestionMode,
				tplSvc,
				txnSvc,
				deps.Logger,
			).WithSubmissions(submSvc, service.ExtractSubmissionToken).
				WithSenderMaxActive(deps.Config.Ingestion.SenderMaxActive)

			switch ingestionMode {
			case "sweep":
				sweepInterval := time.Duration(deps.Config.Ingestion.SweepIntervalSeconds) * time.Second
				sweepWorker = emailIngestion.NewSweepWorker(dirtyFlags, ingestionSvc, sweepInterval, deps.Logger)
			default: // "immediate"
				ingestionWorker = emailIngestion.NewWorker(queue, ingestionSvc, deps.Logger)
			}

			// Fallback sweep runs in all modes (unless interval=0)
			if deps.Config.Ingestion.FallbackSweepIntervalSeconds > 0 {
				fallbackInterval := time.Duration(deps.Config.Ingestion.FallbackSweepIntervalSeconds) * time.Second
				fallbackSweepWorker = emailIngestion.NewFallbackSweepWorker(repo, ingestionSvc, fallbackInterval, deps.Logger)
			}

			var authMw fiber.Handler
			if deps.Config.Ingestion.WebhookAudience != "" {
				var err error
				authMw, err = pubsubauth.New(deps.Config.Ingestion.WebhookAudience, deps.Config.Ingestion.WebhookServiceAccount, deps.Logger)
				if err != nil {
					return nil, fmt.Errorf("failed to initialize pubsubauth middleware: %w", err)
				}
			} else if deps.Config.Server.Environment == "production" {
				return nil, fmt.Errorf("WEBHOOK_AUDIENCE is required in production when email ingestion is enabled")
			}

			wh := webhookHandler.NewHandler(ingestionSvc, deps.Logger)
			wh.RegisterRoutes(api, webhookHandler.ProviderRoute{
				Name:       "gmail",
				Middleware: authMw,
			})

			redisOpt, err := asynq.ParseRedisURI(deps.Config.Redis.URL)
			if err != nil {
				return nil, fmt.Errorf("failed to parse redis URI for asynq: %w", err)
			}
			asynqClient = asynq.NewClient(redisOpt)
			// ml-worker-bound jobs get their own queue for retry/observability
			// scoping, but concurrency into ml-worker itself is capped by a
			// semaphore in the mlworker client (internal/provider/extractor/mlworker),
			// since that guards every caller (asynq jobs, sweep/fallback tickers,
			// etc.), not just this one queue.
			asynqServer = asynq.NewServer(redisOpt, asynq.Config{
				Queues: map[string]int{
					job.QueueCritical: 6,
					job.QueueDefault:  3,
					job.QueueMLWorker: 3,
				},
			})
			jobStatusStore := job.NewStatusStore(deps.RDB)
			asynqMux = asynq.NewServeMux()
			scanProcessor := emailIngestion.NewScanProcessor(ingestionSvc, deps.Logger)
			asynqMux.Handle(job.TypeScan, job.NewHandlerWrapper(jobStatusStore, deps.Logger, scanProcessor))
			asynqMux.Handle(job.TypeSenderScan, job.NewHandlerWrapper(jobStatusStore, deps.Logger, scanProcessor))
			discoveryProcessor := emailIngestion.NewDiscoveryProcessor(ingestionSvc, deps.Logger)
			asynqMux.Handle(job.TypeSenderDiscovery, job.NewHandlerWrapper(jobStatusStore, deps.Logger, discoveryProcessor))

			jobPipeline := job.NewPipeline(asynqClient, jobStatusStore)
			scanSvc := service.NewScanService(jobPipeline)

			rlFactory := ratelimit.NewFactory(ratelimit.NewRedisStore(deps.RDB), deps.Logger)
			scanRL := rlFactory.Build("scan", deps.Config.RateLimit.ScanLimit, deps.Config.RateLimit.ScanWindow,
				func(c *fiber.Ctx) string { return c.Locals("user").(*domain.AuthUser).ID },
				true,
			)
			// Own budget so discovery can't exhaust the post-add scan's limit.
			discoveryRL := rlFactory.Build("discovery", deps.Config.RateLimit.DiscoveryLimit, deps.Config.RateLimit.DiscoveryWindow,
				func(c *fiber.Ctx) string { return c.Locals("user").(*domain.AuthUser).ID },
				true,
			)
			scanHandler.NewHandler(scanSvc, deps.Logger).RegisterRoutes(api, authH.RequireAuth(), scanRL)
			onboardingHandler.NewHandler(scanSvc, deps.Logger).RegisterRoutes(api, authH.RequireAuth(), discoveryRL)
			jobHandler.NewHandler(jobStatusStore, deps.Logger).RegisterRoutes(api, authH.RequireAuth())
		}
	}

	// --- Billing: Plus subscription plumbing (RevenueCat, #198) ---
	// Independent of OAuth/email — needs only the DB pool and JWT auth.
	var billingSvc *service.BillingService
	if authH != nil {
		entRepo := plusentitlementRepo.NewPgRepository(deps.Pool)
		billingEventRepo := billingwebhookeventRepo.NewPgRepository(deps.Pool)
		rcClient := revenuecat.NewHTTPClient(deps.Config.RevenueCat.APIBaseURL, deps.Config.RevenueCat.SecretAPIKey)

		billingSvc = service.NewBillingService(entRepo, billingEventRepo, uRepo, rcClient, deps.Config.RevenueCat, deps.Pool, notificationSvc, deps.Logger)
		if oauthHandlerInst != nil {
			oauthHandlerInst.WithBillingService(billingSvc)
		}
		if txnSvc != nil {
			accessGate := access.NewAccessGate(deps.FeatureFlags, deps.Config.FeatureFlags.UserIDSecret, billingSvc, deps.Logger)
			txnSvc.WithAccessGate(accessGate)
			if ingestionSvc != nil {
				transactionParser := service.NewTransactionParser(extProv, catSvc, curSvc, deps.Logger, deps.FeatureFlags)
				ingestionSvc.WithAI(accessGate, transactionParser)
			}
		}
		plusGate := featureGate(
			deps.FeatureFlags,
			featureflags.FlagPlusPaywall,
			deps.Config.FeatureFlags.UserIDSecret,
		)
		billingHandler.NewHandler(billingSvc, deps.Logger).RegisterRoutes(api, authH.RequireAuth(), plusGate)
		billingWorker = billingWorkerPkg.NewWorker(billingSvc, deps.Config.RevenueCat.WorkerInterval, deps.Config.RevenueCat.WorkerBatchSize, deps.Logger)

		// Warn on a half-configured setup rather than failing silently per request.
		rc := deps.Config.RevenueCat
		if (rc.WebhookAuthHeader == "") != (rc.SecretAPIKey == "") {
			deps.Logger.Warn("billing: RevenueCat is partially configured — webhook auth and secret API key should both be set",
				"webhook_auth_set", rc.WebhookAuthHeader != "", "secret_api_key_set", rc.SecretAPIKey != "")
		}

		// Plus feature handlers:
		//   gates := plusFeatureGates(deps.FeatureFlags, deps.Config.FeatureFlags.UserIDSecret, billingSvc, deps.Logger, entitlement.PlusInsights)
		//   insightsHandler.NewHandler(...).RegisterRoutes(api, append([]fiber.Handler{authH.RequireAuth()}, gates...)...)
		_ = billingSvc
	}

	// Catch-all: unknown paths return 404. Browser requests (Accept: text/html) get a
	// minimal page so users who follow a broken deep link understand what happened.
	frontendURL := deps.Config.Server.FrontendURL
	app.Use(func(c *fiber.Ctx) error {
		if strings.Contains(c.Get("Accept"), "text/html") {
			c.Set("Content-Type", "text/html; charset=utf-8")
			return c.Status(http.StatusNotFound).SendString(notFoundPage(frontendURL))
		}
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": fiber.Map{"code": "NOT_FOUND", "message": "endpoint not found"},
		})
	})

	return &Server{
		app:                     app,
		emailSvc:                emailSvc,
		asynqServer:             asynqServer,
		asynqMux:                asynqMux,
		asynqClient:             asynqClient,
		ingestionWorker:         ingestionWorker,
		sweepWorker:             sweepWorker,
		fallbackSweepWorker:     fallbackSweepWorker,
		billingWorker:           billingWorker,
		notificationWorker:      notificationWorker,
		accountPurgeWorker:      accountPurgeWorker,
		submissionCleanupWorker: submissionCleanupWorker,
		weeklyBriefWorker:       weeklyBriefWorker,
		config:                  &deps,
		logger:                  deps.Logger,
	}, nil
}

// StartBackgroundJobs launches recurring background tasks.
func (s *Server) StartBackgroundJobs(ctx context.Context) {
	// Start before the email-specific early return below.
	if s.billingWorker != nil {
		go s.billingWorker.Run(ctx)
	}
	if s.notificationWorker != nil {
		go s.notificationWorker.Run(ctx)
	}
	if s.weeklyBriefWorker != nil {
		go s.weeklyBriefWorker.Run(ctx)
	}
	if s.asynqServer != nil {
		if err := s.asynqServer.Start(s.asynqMux); err != nil {
			s.logger.Error("failed to start asynq server", "error", err)
		}
	}
	if s.emailSvc == nil {
		return
	}

	intervalHours := s.config.Config.Gmail.WatchRenewalIntervalHours
	if intervalHours <= 0 {
		intervalHours = 24
	}
	interval := time.Duration(intervalHours) * time.Hour

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				s.logger.Info("stopping watch renewal background job")
				return
			case <-ticker.C:
				s.logger.Info("renewing email watch subscriptions")
				s.emailSvc.RenewWatches(ctx)
			}
		}
	}()

	if s.ingestionWorker != nil {
		go s.ingestionWorker.Run(ctx)
	}
	if s.sweepWorker != nil {
		go s.sweepWorker.Run(ctx)
	}
	if s.fallbackSweepWorker != nil {
		go s.fallbackSweepWorker.Run(ctx)
	}
	if s.submissionCleanupWorker != nil {
		go s.submissionCleanupWorker.Run(ctx)
	}
	if s.accountPurgeWorker != nil {
		go s.accountPurgeWorker.Run(ctx)
	}
}

// notFoundPage returns a minimal HTML 404 page for broken deep links opened in a browser.
func notFoundPage(frontendURL string) string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>Page not found · Raydar</title>
  <style>
    *{box-sizing:border-box;margin:0;padding:0}
    body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;background:#fafaf9;color:#1c1c1e;display:flex;align-items:center;justify-content:center;min-height:100vh;padding:24px}
    .card{background:#fff;border-radius:16px;padding:40px 32px;max-width:400px;width:100%;text-align:center;box-shadow:0 1px 3px rgba(0,0,0,.08),0 8px 24px rgba(0,0,0,.04)}
    h1{font-size:18px;font-weight:600;margin-bottom:8px}
    p{font-size:15px;color:#6b6b6b;line-height:1.5;margin-bottom:28px}
    a{display:inline-block;background:#1c1c1e;color:#fff;text-decoration:none;font-size:15px;font-weight:500;padding:12px 24px;border-radius:10px}
    a:hover{opacity:.85}
  </style>
</head>
<body>
  <div class="card">
    <h1>This link isn't available</h1>
    <p>The link you followed may have expired or doesn't exist. Open the Raydar app to continue.</p>
    <a href="` + html.EscapeString(frontendURL) + `">Visit Raydar</a>
  </div>
</body>
</html>`
}

// Run starts the HTTP server on the given address (e.g. ":8080").
func (s *Server) Run(addr string) error {
	s.logger.Info("starting server", "address", addr)
	return s.app.Listen(addr)
}

// Shutdown gracefully stops the HTTP server.
func (s *Server) Shutdown() error {
	s.logger.Info("shutting down server")
	if s.asynqServer != nil {
		s.asynqServer.Shutdown()
	}
	if s.asynqClient != nil {
		if err := s.asynqClient.Close(); err != nil {
			s.logger.Error("failed to close asynq client", "error", err)
		}
	}
	return s.app.Shutdown()
}
