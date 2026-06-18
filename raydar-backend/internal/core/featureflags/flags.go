// Package featureflags wraps GrowthBook. See docs/feature-flags.md.
package featureflags

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type FeatureFlags interface {
	IsEnabled(ctx context.Context, flag Flag, evalCtx EvalContext) bool
	Close() error
}

// Flag carries its default so call sites can't swap polarity. Kill-switches
// use Default: true to fail closed when the SDK is unreachable.
type Flag struct {
	Key     string
	Default bool
}

var FlagPlusPaywall = Flag{Key: "enable_plus_paywall", Default: false}

// Per-row kill-switches for the paywall "What's included" list. Default true
// (fail-open to the aspirational value prop); flip off until each feature ships.
var (
	FlagPlusFeatureAi               = Flag{Key: "enable_plus_feature_ai", Default: true}
	FlagPlusFeatureRecurring        = Flag{Key: "enable_plus_feature_recurring", Default: true}
	FlagPlusFeatureInsights         = Flag{Key: "enable_plus_feature_insights", Default: true}
	FlagPlusFeatureCustomCategories = Flag{Key: "enable_plus_feature_custom_categories", Default: true}
	FlagPlusFeatureBudgetAlerts     = Flag{Key: "enable_plus_feature_budget_alerts", Default: true}
	FlagPlusFeatureHousehold        = Flag{Key: "enable_plus_feature_household", Default: true}
	FlagPlusFeatureNetWorth         = Flag{Key: "enable_plus_feature_net_worth", Default: true}
	FlagPlusFeatureTaxExport        = Flag{Key: "enable_plus_feature_tax_export", Default: true}
)

var FlagSubmitNewBank = Flag{Key: "enable_submit_new_bank", Default: false}

var (
	FlagConversionBus    = Flag{Key: "enable_conversion_bus", Default: false}
	FlagConversionTenure = Flag{Key: "enable_conversion_tenure", Default: false}
)

var AllFlags = []Flag{
	FlagPlusPaywall,
	FlagPlusFeatureAi,
	FlagPlusFeatureRecurring,
	FlagPlusFeatureInsights,
	FlagPlusFeatureCustomCategories,
	FlagPlusFeatureBudgetAlerts,
	FlagPlusFeatureHousehold,
	FlagPlusFeatureNetWorth,
	FlagPlusFeatureTaxExport,
	FlagSubmitNewBank,
	FlagConversionBus,
	FlagConversionTenure,
}

type EvalContext struct {
	UserHash           string
	CountryOfResidence string
	CountriesOfBanking []string
	PlanTier           string
}

type errorDedupe struct {
	last sync.Map
}

const dedupeWindow = 5 * time.Minute

func (d *errorDedupe) shouldLog(flagKey, errKind string) bool {
	key := flagKey + "|" + errKind
	now := time.Now()
	prev, loaded := d.last.LoadOrStore(key, now)
	if !loaded {
		return true
	}
	if last, ok := prev.(time.Time); ok && now.Sub(last) >= dedupeWindow {
		d.last.Store(key, now)
		return true
	}
	return false
}

func logOnce(d *errorDedupe, logger *slog.Logger, flag Flag, errKind, msg string, kvs ...any) {
	if d == nil || logger == nil || !d.shouldLog(flag.Key, errKind) {
		return
	}
	args := append([]any{"flag", flag.Key, "err_kind", errKind}, kvs...)
	logger.Warn(msg, args...)
}
