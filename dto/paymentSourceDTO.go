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

// UpdatePaymentSourceRequest represents a request to update all payment source fields
type UpdatePaymentSourceRequest struct {
	UserID      string   `json:"userId" validate:"required"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Color       string   `json:"color"`
	AccessTo    []string `json:"accessTo"`
}

// BulkCreatePaymentSourcesRequest represents a request to bulk create payment sources
type BulkCreatePaymentSourcesRequest struct {
	PaymentSources []PaymentSourceCreateRequest `json:"paymentSources" validate:"required,min=1"`
}

// BulkCreatePaymentSourcesResponse represents the response from bulk create payment sources
type BulkCreatePaymentSourcesResponse struct {
	CreatedCount   int                            `json:"createdCount"`
	FailedCount    int                            `json:"failedCount"`
	PaymentSources []*PaymentSourceCreateResponse `json:"paymentSources"`
	Errors         []BulkCreateError              `json:"errors"`
}

// PaymentSourceCreateResponse represents a created payment source response
type PaymentSourceCreateResponse struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Color       string   `json:"color"`
	IsActive    int      `json:"isActive"`
	CreatedBy   string   `json:"createdBy"`
	CreatedAt   int64    `json:"createdAt"`
	UpdatedAt   int64    `json:"updatedAt"`
	AccessTo    []string `json:"accessTo"`
	IsDefault   bool     `json:"isDefault"`
	Version     int      `json:"version"`
}
