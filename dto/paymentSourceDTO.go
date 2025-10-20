package dto

// PaymentSourceCreateRequest represents a request to create a payment source
type PaymentSourceCreateRequest struct {
	ID          string   `json:"id"`
	Name        string   `json:"name" validate:"required,min=1,max=100"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Color       string   `json:"color"`
	IsDefault   bool     `json:"isDefault"` // Defaults to false
	CreatedBy   string   `json:"createdBy"` // User ID creating this payment source (empty = default payment source)
	AccessTo    []string `json:"accessTo"`
}

// DeletePaymentSourceRequest represents a request to delete a payment source
type DeletePaymentSourceRequest struct {
	UserID string `json:"userId" validate:"required"`
}

// UpdatePaymentSourceNameRequest represents a request to update payment source name
type UpdatePaymentSourceNameRequest struct {
	UserID string `json:"userId" validate:"required"`
	Name   string `json:"name" validate:"required,min=1,max=100"`
}

// UpdatePaymentSourceDescriptionRequest represents a request to update payment source description
type UpdatePaymentSourceDescriptionRequest struct {
	UserID      string `json:"userId" validate:"required"`
	Description string `json:"description"`
}

// UpdatePaymentSourceIconRequest represents a request to update payment source icon
type UpdatePaymentSourceIconRequest struct {
	UserID string `json:"userId" validate:"required"`
	Icon   string `json:"icon"`
}

// UpdatePaymentSourceColorRequest represents a request to update payment source color
type UpdatePaymentSourceColorRequest struct {
	UserID string `json:"userId" validate:"required"`
	Color  string `json:"color"`
}

// UpdatePaymentSourceAccessToRequest represents a request to update payment source accessTo
type UpdatePaymentSourceAccessToRequest struct {
	UserID   string   `json:"userId" validate:"required"`
	AccessTo []string `json:"accessTo"`
}

