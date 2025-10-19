package models

type Transaction struct {
	ID              string  `json:"id"`
	AccountID       string  `json:"accountId"`
	CategoryID      string  `json:"categoryId"`
	PaymentSourceID string  `json:"paymentSourceId"`
	Amount          float64 `json:"amount"`
	Description     string  `json:"description"`
	Type            string  `json:"type"`
	TransactionDate int64   `json:"transactionDate"`
	IsActive        int     `json:"isActive"`
	CreatedBy       string  `json:"createdBy"`
	CreatedAt       int64   `json:"createdAt"`
	UpdatedAt       int64   `json:"updatedAt"`
	Version         int     `json:"version"`
}
