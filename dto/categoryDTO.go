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
