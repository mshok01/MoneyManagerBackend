package dto

// CategoryCreateRequest represents a request to create a category
type CategoryCreateRequest struct {
	ID           string   `json:"id"`
	Name         string   `json:"name" validate:"required,min=1,max=100"`
	Description  string   `json:"description"`
	Icon         string   `json:"icon"`
	Color        string   `json:"color"`
	IsDefault    bool     `json:"isDefault"`                        // Defaults to false
	CategoryType int      `json:"categoryType" validate:"required"` // 0=expense, 1=income
	CreatedBy    string   `json:"createdBy"`                        // User ID creating this category (empty = default category)
	AccessTo     []string `json:"accessTo"`
}

// DeleteCategoryRequest represents a request to delete a category
type DeleteCategoryRequest struct {
	UserID string `json:"userId" validate:"required"`
}

// UpdateCategoryNameRequest represents a request to update category name
type UpdateCategoryNameRequest struct {
	UserID string `json:"userId" validate:"required"`
	Name   string `json:"name" validate:"required,min=1,max=100"`
}

// UpdateCategoryDescriptionRequest represents a request to update category description
type UpdateCategoryDescriptionRequest struct {
	UserID      string `json:"userId" validate:"required"`
	Description string `json:"description"`
}

// UpdateCategoryIconRequest represents a request to update category icon
type UpdateCategoryIconRequest struct {
	UserID string `json:"userId" validate:"required"`
	Icon   string `json:"icon"`
}

// UpdateCategoryColorRequest represents a request to update category color
type UpdateCategoryColorRequest struct {
	UserID string `json:"userId" validate:"required"`
	Color  string `json:"color"`
}

// UpdateCategoryAccessToRequest represents a request to update category accessTo
type UpdateCategoryAccessToRequest struct {
	UserID   string   `json:"userId" validate:"required"`
	AccessTo []string `json:"accessTo"`
}
