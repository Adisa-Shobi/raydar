package featureflags

import (
	"context"
	"fmt"
	"log/slog"

	gb "github.com/growthbook/growthbook-golang"

	"github.com/shobi/raydar-backend/internal/core/config"
)

type gbClient struct {
	client *gb.Client
	logger *slog.Logger
	dedupe *errorDedupe
}

// MinUserIDSecretBytes is the minimum acceptable length of the HMAC key used
// to hash user UUIDs before they are sent to GrowthBook. A short secret allows
// offline brute-force recovery if a (uuid, hash) pair leaks.
const MinUserIDSecretBytes = 32

func New(ctx context.Context, cfg config.FeatureFlagsConfig, logger *slog.Logger) (FeatureFlags, error) {
	var inner FeatureFlags
	if cfg.ClientKey == "" {
		logger.Info("feature flags: noop mode (client key empty)")
		inner = noop{}
	} else {
		if len(cfg.UserIDSecret) < MinUserIDSecretBytes {
			return nil, fmt.Errorf("GROWTHBOOK_USER_ID_SECRET must be >= %d bytes when GROWTHBOOK_CLIENT_KEY is set (got %d)", MinUserIDSecretBytes, len(cfg.UserIDSecret))
		}
		gbImpl, err := newGrowthBook(ctx, cfg, logger)
		if err != nil {
			return nil, fmt.Errorf("init growthbook: %w", err)
		}
		inner = gbImpl
	}
	return withOverrides(inner, cfg.OverrideString), nil
}

func newGrowthBook(ctx context.Context, cfg config.FeatureFlagsConfig, logger *slog.Logger) (*gbClient, error) {
	opts := []gb.ClientOption{
		gb.WithClientKey(cfg.ClientKey),
		gb.WithApiHost(cfg.APIHost),
		gb.WithLogger(logger),
		gb.WithExperimentCallback(experimentCallback(logger)),
	}
	if cfg.EnableSSE {
		opts = append(opts, gb.WithSseDataSource())
	}

	client, err := gb.NewClient(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("new client: %w", err)
	}

	loadCtx, cancel := context.WithTimeout(ctx, cfg.InitTimeout)
	defer cancel()
	if err := client.EnsureLoaded(loadCtx); err != nil {
		// Initial load failed; SDK still serves defaults from internal cache.
		// Don't block startup on remote availability.
		logger.Warn("feature flags: initial load failed, serving defaults",
			"error", err, "api_host", cfg.APIHost)
	} else {
		logger.Info("feature flags: connected", "api_host", cfg.APIHost, "sse", cfg.EnableSSE)
	}

	return &gbClient{
		client: client,
		logger: logger,
		dedupe: &errorDedupe{},
	}, nil
}

func (g *gbClient) IsEnabled(ctx context.Context, flag Flag, evalCtx EvalContext) bool {
	child, err := g.client.WithAttributes(buildAttributes(evalCtx))
	if err != nil {
		logOnce(g.dedupe, g.logger, flag, "attributes", "feature flags: failed to set attributes, returning default", "error", err)
		return flag.Default
	}

	result := child.EvalFeature(ctx, flag.Key)
	if result.Source == gb.UnknownFeatureResultSource {
		logOnce(g.dedupe, g.logger, flag, "unknown_key", "feature flags: key not found in GrowthBook, returning default")
		return flag.Default
	}
	return result.On
}

func (g *gbClient) Close() error {
	return g.client.Close()
}

func buildAttributes(ec EvalContext) gb.Attributes {
	attrs := gb.Attributes{}
	if ec.UserHash != "" {
		attrs["id"] = ec.UserHash
		attrs["user_hash"] = ec.UserHash
	}
	if ec.CountryOfResidence != "" {
		attrs["country_of_residence"] = ec.CountryOfResidence
	}
	if len(ec.CountriesOfBanking) > 0 {
		attrs["countries_of_banking"] = ec.CountriesOfBanking
	}
	if ec.PlanTier != "" {
		attrs["plan_tier"] = ec.PlanTier
	}
	return attrs
}

func experimentCallback(logger *slog.Logger) gb.ExperimentCallback {
	return func(ctx context.Context, exp *gb.Experiment, result *gb.ExperimentResult, _ any) {
		if exp == nil || result == nil {
			return
		}
		logger.Info("feature flags: experiment exposure",
			"experiment", exp.Key,
			"variation", result.VariationId,
			"in_experiment", result.InExperiment,
		)
	}
}
