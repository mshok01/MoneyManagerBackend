package models

type Category struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Icon         string   `json:"icon"`
	Color        string   `json:"color"`
	IsActive     int      `json:"isActive"`
	CreatedBy    string   `json:"createdBy"`
	CreatedAt    int64    `json:"createdAt"`
	UpdatedAt    int64    `json:"updatedAt"`
	AccessTo     []string `json:"accessTo"`
	CategoryType int      `json:"categoryType"` // 0=expense, 1=income
	IsDefault    bool     `json:"isDefault"`
	Version      int      `json:"version"`
}
