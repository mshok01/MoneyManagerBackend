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

type SocialSignInRequest struct {
	FirebaseIdToken string            `json:"firebaseIdToken" validate:"required"`
	FirebaseUid     string            `json:"firebaseUid" validate:"required"`
	DeviceId        string            `json:"deviceId" validate:"required"`
	User            CreateUserRequest `json:"user" validate:"required"`
	Device          DeviceAuthRequest `json:"device" validate:"required"`
	FCMToken        string            `json:"fcmToken"` // optional
	IsGoogle        bool              `json:"isGoogle" validate:"required"`
}

// AnonymousAuthResponse represents the response for anonymous authentication
type AnonymousAuthResponse struct {
	User          *models.User      `json:"user"`
	Accounts      []*models.Account `json:"accounts"`
	Device        *models.Device    `json:"device"`
	AuthToken     string            `json:"authToken"`     // JWT token
	FirebaseToken string            `json:"firebaseToken"` // Firebase custom token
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

// LinkAccountRequest represents a request to link a new Google account
// Used when user is linking Google account for the first time
type LinkAccountRequest struct {
	AnonymousIdToken string `json:"anonymousIdToken" validate:"required"`
	Email            string `json:"email" validate:"required,email"`
	Name             string `json:"name"`
	ProfilePic       string `json:"profilePic"` // optional
}

// LinkAccountResponse represents the response after linking a new Google account
type LinkAccountResponse struct {
	User *models.User `json:"user"`
}

// MergeAnonymousAccountRequest represents a request to merge anonymous account data
type MergeAnonymousAccountRequest struct {
	AnonymouseUserId string `json:"anonymouseUserId" validate:"required"`
	FirebaseUUID     string `json:"firebaseUUID" validate:"required"`
	DeviceId         string `json:"deviceId" validate:"required"`
}

// LinkExistingAccountRequest represents a request to link an existing Google account
// Used when user is linking Google account that already has user data
type LinkExistingAccountRequest struct {
	AnonymousIdToken string `json:"anonymousIdToken" validate:"required"`
	GoogleIdToken    string `json:"googleIdToken" validate:"required"`
	AnonymousUserId  string `json:"anonymousUserId" validate:"required"`
	GoogleUserId     string `json:"googleUserId" validate:"required"`
}

// LinkExistingAccountResponse represents the response after linking an existing Google account
type LinkExistingAccountResponse struct {
	User          *models.User           `json:"user"`
	AuthToken     string                 `json:"authToken"`     // JWT token
	FirebaseToken string                 `json:"firebaseToken"` // Firebase custom token
	MergedData    map[string]interface{} `json:"mergedData"`    // Data migration status
}
