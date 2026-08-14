package domain

// TransactionCategory represents a row from the transaction_categories table.
type TransactionCategory struct {
	ID          string
	Name        string
	Description *string
}
