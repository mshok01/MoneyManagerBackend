package models

type User struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	ProfilePic   string `json:"profilePic"`
	CurrencyCode string `json:"currencyCode"`
	CurrencyName string `json:"currencyName"`
	IsActive     int    `json:"isActive"`
	CreatedAt    int64  `json:"createdAt"`
	UpdatedAt    int64  `json:"updatedAt"`
	FirebaseUID  string `json:"firebaseUID"`
	Version      int    `json:"version"`
}
