package domain

type NotificationPreferences struct {
	WeeklyBrief               bool    `json:"weekly_brief"`
	SpendingAlerts            bool    `json:"spending_alerts"`
	LargeTransactionThreshold float64 `json:"large_transaction_threshold"`
	ReviewNeeded              bool    `json:"review_needed"`
}

type UserSettings struct {
	Timezone                string
	DateFormat              string
	BaseCurrency            string
	NotificationPreferences NotificationPreferences
}

type UpdateSettingsParams struct {
	Timezone                *string
	DateFormat              *string
	BaseCurrency            *string
	NotificationPreferences *NotificationPreferences
}
