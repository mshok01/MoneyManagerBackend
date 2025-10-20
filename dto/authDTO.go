package dto

import (
	"github.com/moneymanager/moneymanager-backend/models"
)

// AnonymousAuthRequest represents a request for anonymous authentication
type AnonymousAuthRequest struct {
	FirebaseIdToken string            `json:"firebaseIdToken" validate:"required"`
	FirebaseUid     string            `json:"firebaseUid" validate:"required"`
	User            CreateUserRequest `json:"user" validate:"required"`
	Device          DeviceAuthRequest `json:"device" validate:"required"`
	FCMToken        string            `json:"fcmToken"` // optional
}

// AnonymousAuthResponse represents the response for anonymous authentication
type AnonymousAuthResponse struct {
	User          *models.User    `json:"user"`
	Account       *models.Account `json:"account"`
	Device        *models.Device  `json:"device"`
	AuthToken     string          `json:"authToken"`     // JWT token
	FirebaseToken string          `json:"firebaseToken"` // Firebase custom token
}

// DeviceAuthRequest represents device information for authentication
type DeviceAuthRequest struct {
	ID                 string `json:"id"`           // optional, auto-generated if not provided
	PlatformType       string `json:"platformType"` // optional
	OS                 string `json:"os"`           // optional
	OSVersion          string `json:"osVersion"`    // optional
	CountryCode        string `json:"countryCode"`  // optional
	CountryName        string `json:"countryName"`  // optional
	AppVersion         string `json:"appVersion" validate:"required"`
	AppBuildNumber     int    `json:"appBuildNumber" validate:"required"`
	DeviceManufacturer string `json:"deviceManufacturer"` // optional
	LangCode           string `json:"langCode"`           // optional
	Timezone           string `json:"timezone"`           // optional
	TimezoneOffset     int    `json:"timezoneOffset"`     // optional
}
