package access

import "github.com/shobi/raydar-backend/internal/core/featureflags"

// Feature pairs a feature flag with its 402 wire name so they can't drift apart.
type Feature struct {
	Flag featureflags.Flag
	Name string // details.feature in 402 body; mobile uses this to pick paywall context
}

// Plus feature registry. One entry per gateable Plus feature; add here as features land.
var (
	PlusAi               = Feature{Flag: featureflags.FlagPlusFeatureAi, Name: "ai"}
	PlusRecurring        = Feature{Flag: featureflags.FlagPlusFeatureRecurring, Name: "recurring"}
	PlusInsights         = Feature{Flag: featureflags.FlagPlusFeatureInsights, Name: "insights"}
	PlusCustomCategories = Feature{Flag: featureflags.FlagPlusFeatureCustomCategories, Name: "custom_categories"}
	PlusBudgetAlerts     = Feature{Flag: featureflags.FlagPlusFeatureBudgetAlerts, Name: "budget_alerts"}
	PlusHousehold        = Feature{Flag: featureflags.FlagPlusFeatureHousehold, Name: "household"}
	PlusNetWorth         = Feature{Flag: featureflags.FlagPlusFeatureNetWorth, Name: "net_worth"}
	PlusTaxExport        = Feature{Flag: featureflags.FlagPlusFeatureTaxExport, Name: "tax_export"}
)
