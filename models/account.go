package models

type Account struct {
	ID               string      `json:"id"`
	Name             string      `json:"name"`
	Description      string      `json:"description"`
	Pic              string      `json:"pic"`
	IsActive         int         `json:"isActive"`
	CreatedBy        string      `json:"createdBy"`
	CreatedAt        int64       `json:"createdAt"`
	UpdatedAt        int64       `json:"updatedAt"`
	Members          []string    `json:"members"`
	Admins           []string    `json:"admins"`
	BaseCurrency     string      `json:"baseCurrency"`
	BaseCurrencyName string      `json:"baseCurrencyName"`
	AccountType      int         `json:"accountType"` // home/apartment etc
	MembersJoinedAt  interface{} `json:"membersJoinedAt"`
	Version          int         `json:"version"`
}
