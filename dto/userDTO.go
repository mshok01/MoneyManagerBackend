package dto

// CreateUserRequest represents a request to create a new user
type CreateUserRequest struct {
	ID           string `json:"id"`                                     // optional, auto-generated if not provided
	Name         string `json:"name" validate:"required,min=1,max=100"` // mandatory
	Email        string `json:"email"`                                  // optional
	ProfilePic   string `json:"profilePic"`                             // optional
	CurrencyCode string `json:"currencyCode" validate:"required"`       // mandatory
	CurrencyName string `json:"currencyName"`                           // optional
	FirebaseUID  string `json:"firebaseUID"`                            // optional, can be provided separately in AnonymousAuthRequest
	IsActive     int    `json:"isActive"`                               // optional, defaults to 1
}

// UpdateUserRequest represents a request to update an entire user
type UpdateUserRequest struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	ProfilePic   string `json:"profilePic"`
	CurrencyCode string `json:"currencyCode"`
	CurrencyName string `json:"currencyName"`
	FirebaseUID  string `json:"firebaseUID"`
	IsActive     int    `json:"isActive"`
}

// DeleteUserRequest represents a request to delete a user
type DeleteUserRequest struct {
	// No additional fields needed - user ID comes from URL
}

// GetUserRequest represents a request to get a user
type GetUserRequest struct {
	// No additional fields needed - user ID comes from URL
}

// UpdateUserNameRequest represents a request to update user name
type UpdateUserNameRequest struct {
	Name string `json:"name" validate:"required,min=1,max=100"`
}

// UpdateUserEmailRequest represents a request to update user email
type UpdateUserEmailRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// UpdateUserProfilePicRequest represents a request to update user profile picture
type UpdateUserProfilePicRequest struct {
	ProfilePic string `json:"profilePic"`
}

// UpdateUserCurrencyRequest represents a request to update user currency
type UpdateUserCurrencyRequest struct {
	CurrencyCode string `json:"currencyCode" validate:"required"`
	CurrencyName string `json:"currencyName"`
}

// UpdateUserFirebaseUIDRequest represents a request to update user Firebase UID
type UpdateUserFirebaseUIDRequest struct {
	FirebaseUID string `json:"firebaseUID" validate:"required"`
}
