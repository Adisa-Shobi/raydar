package domain

import "fmt"

type NotificationPreferences struct {
	WeeklyBrief               bool    `json:"weekly_brief"`
	SpendingAlerts            bool    `json:"spending_alerts"`
	LargeTransactionThreshold float64 `json:"large_transaction_threshold"`
	MonthlySpendingLimit      float64 `json:"monthly_spending_limit"`
	ReviewNeeded              bool    `json:"review_needed"`
}

func (p *NotificationPreferences) Validate() error {
	if p.LargeTransactionThreshold < 0 {
		return fmt.Errorf("large_transaction_threshold must be non-negative")
	}
	if p.MonthlySpendingLimit < 0 {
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
