package dto

// AddTransactionRequest represents a request to add a new transaction
type AddTransactionRequest struct {
	ID              string  `json:"id"`                                  // optional, auto-generated if not provided
	AccountID       string  `json:"accountId"`                           // optional
	CategoryID      string  `json:"categoryId" validate:"required"`      // mandatory
	PaymentSourceID string  `json:"paymentSourceId" validate:"required"` // mandatory
	Amount          float64 `json:"amount" validate:"required,gt=0"`     // mandatory, must be > 0
	Description     string  `json:"description"`                         // optional
	Type            string  `json:"type" validate:"required"`            // mandatory
	TransactionDate int64   `json:"transactionDate"`                     // optional, defaults to current time
	IsActive        int     `json:"isActive"`                            // optional, defaults to 1
	CreatedBy       string  `json:"createdBy" validate:"required"`       // mandatory
}

// UpdateTransactionRequest represents a request to update a transaction
type UpdateTransactionRequest struct {
	CreatedBy       string  `json:"createdBy" validate:"required"` // mandatory for authorization
	CategoryID      string  `json:"categoryId"`                    // optional
	PaymentSourceID string  `json:"paymentSourceId"`               // optional
	Amount          float64 `json:"amount"`                        // optional
	Description     string  `json:"description"`                   // optional
	Type            string  `json:"type"`                          // optional
	TransactionDate int64   `json:"transactionDate"`               // optional
	IsActive        int     `json:"isActive"`                      // optional
}

// DeleteTransactionRequest represents a request to delete a transaction
type DeleteTransactionRequest struct {
	CreatedBy string `json:"createdBy" validate:"required"` // mandatory for authorization
}

// UpdateCategoryIdRequest represents a request to update category ID
type UpdateCategoryIdRequest struct {
	CreatedBy  string `json:"createdBy" validate:"required"`  // mandatory for authorization
	CategoryID string `json:"categoryId" validate:"required"` // mandatory
}

// UpdateAmountRequest represents a request to update amount
type UpdateAmountRequest struct {
	CreatedBy string  `json:"createdBy" validate:"required"`   // mandatory for authorization
	Amount    float64 `json:"amount" validate:"required,gt=0"` // mandatory, must be > 0
}

// UpdateDescriptionRequest represents a request to update description
type UpdateDescriptionRequest struct {
	CreatedBy   string `json:"createdBy" validate:"required"` // mandatory for authorization
	Description string `json:"description"`                   // optional
}

// UpdateTypeRequest represents a request to update transaction type
type UpdateTypeRequest struct {
	CreatedBy string `json:"createdBy" validate:"required"` // mandatory for authorization
	Type      string `json:"type" validate:"required"`      // mandatory
}

// UpdateTransactionDateRequest represents a request to update transaction date
type UpdateTransactionDateRequest struct {
	CreatedBy       string `json:"createdBy" validate:"required"` // mandatory for authorization
	TransactionDate int64  `json:"transactionDate"`               // optional
}

// GetTransactionsByAccountAndTimestampRequest represents a request to get transactions by account and timestamp
type GetTransactionsByAccountAndTimestampRequest struct {
	AccountID string `json:"accountId" validate:"required"` // mandatory
	Timestamp int64  `json:"timestamp" validate:"required"` // mandatory, milliseconds since epoch
}
