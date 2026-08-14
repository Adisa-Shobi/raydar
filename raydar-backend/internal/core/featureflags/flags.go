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

// Per-feature Plus flags. Default false (fail-closed); a feature is dark until turned on
// in GrowthBook. Dual-duty: gates the endpoint AND drives the paywall feature list.
// DEPLOY: set all 8 ON in GrowthBook before merging — remote value wins over code default.
var (
	FlagPlusFeatureAi               = Flag{Key: "enable_plus_feature_ai", Default: false}
	FlagPlusFeatureRecurring        = Flag{Key: "enable_plus_feature_recurring", Default: false}
	FlagPlusFeatureInsights         = Flag{Key: "enable_plus_feature_insights", Default: false}
	FlagPlusFeatureCustomCategories = Flag{Key: "enable_plus_feature_custom_categories", Default: false}
	FlagPlusFeatureBudgetAlerts     = Flag{Key: "enable_plus_feature_budget_alerts", Default: false}
	FlagPlusFeatureHousehold        = Flag{Key: "enable_plus_feature_household", Default: false}
	FlagPlusFeatureNetWorth         = Flag{Key: "enable_plus_feature_net_worth", Default: false}
	FlagPlusFeatureTaxExport        = Flag{Key: "enable_plus_feature_tax_export", Default: false}
)

var FlagSubmitNewBank = Flag{Key: "enable_submit_new_bank", Default: false}

// FlagBudget dark-launches the whole Budget feature (Spending tab, /budget
// endpoint, pace notification). Fail-closed.
var FlagBudget = Flag{Key: "enable_budget", Default: false}

var (
	FlagConversionBus         = Flag{Key: "enable_conversion_bus", Default: false}
	FlagConversionTenure      = Flag{Key: "enable_conversion_tenure", Default: false}
	FlagConversionTrialEnding = Flag{Key: "enable_conversion_trial_ending", Default: false}

	FlagRobustCurrencyHeuristic = Flag{Key: "enable_robust_currency_heuristic", Default: false}
)

// Enforcement toggle: off (default) means ingestion runs unconditionally.
var FlagEnforceTrialGate = Flag{Key: "enforce_trial_ingestion_gate", Default: false}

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
	FlagBudget,
	FlagConversionBus,
	FlagConversionTenure,
	FlagConversionTrialEnding,
	FlagRobustCurrencyHeuristic,
	FlagEnforceTrialGate,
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
