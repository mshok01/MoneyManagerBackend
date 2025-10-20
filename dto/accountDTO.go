package dto

// AccountCreateRequest represents a request to create an account
type AccountCreateRequest struct {
	Name             string `json:"name" validate:"required,min=1,max=50"`
	Description      string `json:"description" validate:"max=200"`
	Pic              string `json:"pic"`
	BaseCurrency     string `json:"baseCurrency" validate:"required,len=3"`
	BaseCurrencyName string `json:"baseCurrencyName" validate:"required"`
	AccountType      int    `json:"accountType"`
}

// AccountUpdateRequest represents a request to update account general info
type AccountUpdateRequest struct {
	Name        string `json:"name" validate:"omitempty,min=1,max=50"`
	Description string `json:"description" validate:"omitempty,max=200"`
	AccountType int    `json:"accountType"`
}

// UpdateAccountPicRequest represents a request to update account picture
type UpdateAccountPicRequest struct {
	Pic string `json:"pic" validate:"required"`
}

// UpdateAccountNameRequest represents a request to update account name
type UpdateAccountNameRequest struct {
	Name string `json:"name" validate:"required,min=1,max=50"`
}

// UpdateAccountDescriptionRequest represents a request to update account description
type UpdateAccountDescriptionRequest struct {
	Description string `json:"description" validate:"max=200"`
}

// UpdateAccountCurrencyRequest represents a request to update account currency
type UpdateAccountCurrencyRequest struct {
	BaseCurrency     string `json:"baseCurrency" validate:"required,len=3"`
	BaseCurrencyName string `json:"baseCurrencyName" validate:"required"`
}

// AddMemberRequest represents a request to add a member to an account
type AddMemberRequest struct {
	UserID string `json:"userId" validate:"required"`
}

// AddAdminRequest represents a request to add an admin to an account
type AddAdminRequest struct {
	UserID string `json:"userId" validate:"required"`
}

// RemoveMemberRequest represents a request to remove a member from an account
type RemoveMemberRequest struct {
	UserID string `json:"userId" validate:"required"`
}

// RemoveAdminRequest represents a request to remove an admin from an account
type RemoveAdminRequest struct {
	UserID string `json:"userId" validate:"required"`
}

