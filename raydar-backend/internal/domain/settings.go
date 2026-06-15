package domain

import "fmt"

// ChannelPrefs is a per-category on/off switch for each delivery channel.
//
// InApp is informational and effectively always-on: the notifications row IS the
// in-app delivery + audit record and is written on every dispatch (it's also the
// FK parent for push/email deliveries), so it can't be suppressed server-side.
// The mobile prefs UI should not expose an in_app toggle.
type ChannelPrefs struct {
	Push  bool `json:"push"`
	Email bool `json:"email"`
	InApp bool `json:"in_app"`
}

// NotificationThresholds holds the numeric gates for spending alerts.
type NotificationThresholds struct {
	LargeTransactionThreshold float64 `json:"large_transaction_threshold"`
	MonthlySpendingLimit      float64 `json:"monthly_spending_limit"`
}

// NotificationPreferences is a category x channel matrix plus thresholds.
// Categories are string-keyed so a category present in code but absent from a
// user's stored prefs degrades gracefully (see ChannelsFor) rather than failing.
type NotificationPreferences struct {
	Channels   map[string]ChannelPrefs `json:"channels"`
	Thresholds NotificationThresholds  `json:"thresholds"`
}

// ChannelsFor returns the channels enabled for a category. If the user has no
// stored preference for a category, defaults to all-on for categories in
// CategoryDefaultsAllOn, or in_app-only otherwise.
func (p NotificationPreferences) ChannelsFor(category string) ChannelPrefs {
	if c, ok := p.Channels[category]; ok {
		return c
	}
	if CategoryDefaultsAllOn[category] {
		return ChannelPrefs{Push: true, Email: true, InApp: true}
	}
	return ChannelPrefs{InApp: true}
}

func (p *NotificationPreferences) Validate() error {
	if p.Thresholds.LargeTransactionThreshold < 0 {
		return fmt.Errorf("large_transaction_threshold must be non-negative")
	}
	if p.Thresholds.MonthlySpendingLimit < 0 {
		return fmt.Errorf("monthly_spending_limit must be non-negative")
	}
	return nil
}

type UserSettings struct {
	Timezone                string
	DateFormat              string
	BaseCurrency            string
	CountryOfResidence      string
	CountriesOfBanking      []string
	NotificationPreferences NotificationPreferences
}

type UpdateSettingsParams struct {
	Timezone                *string
	DateFormat              *string
	BaseCurrency            *string
	CountryOfResidence      *string
	CountriesOfBanking      *[]string
	NotificationPreferences *NotificationPreferences
}
