package dto

// AddDeviceRequest represents a request to add a new device
type AddDeviceRequest struct {
	ID                 string `json:"id"`
	PlatformType       string `json:"platformType"` // 'android' or 'ios' - optional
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
	FCMToken           string `json:"fcmToken" validate:"required"`
	UserId             string `json:"userId" validate:"required"`
}

// UpdateDeviceRequest represents a request to update a device
type UpdateDeviceRequest struct {
	UserId             string `json:"userId" validate:"required"`
	PlatformType       string `json:"platformType"`
	OS                 string `json:"os"`
	OSVersion          string `json:"osVersion"`
	CountryCode        string `json:"countryCode"`
	CountryName        string `json:"countryName"`
	AppVersion         string `json:"appVersion"`
	AppBuildNumber     int    `json:"appBuildNumber"`
	DeviceManufacturer string `json:"deviceManufacturer"`
	LangCode           string `json:"langCode"`
	Timezone           string `json:"timezone"`
	TimezoneOffset     int    `json:"timezoneOffset"`
	FCMToken           string `json:"fcmToken"`
}

// UpdateVersionBuildRequest represents a request to update app version and build number
type UpdateVersionBuildRequest struct {
	UserId         string `json:"userId" validate:"required"`
	AppVersion     string `json:"appVersion" validate:"required"`
	AppBuildNumber int    `json:"appBuildNumber" validate:"required"`
}

// UpdateFCMTokenRequest represents a request to update FCM token
type UpdateFCMTokenRequest struct {
	UserId   string `json:"userId" validate:"required"`
	FCMToken string `json:"fcmToken" validate:"required"`
}

// UpdateLangCodeRequest represents a request to update language code
type UpdateLangCodeRequest struct {
	UserId   string `json:"userId" validate:"required"`
	LangCode string `json:"langCode" validate:"required"`
}

// UpdateDeviceDetailsRequest represents a request to update device details
type UpdateDeviceDetailsRequest struct {
	UserId             string `json:"userId" validate:"required"`
	DeviceManufacturer string `json:"deviceManufacturer"`
	PlatformType       string `json:"platformType"`
	OS                 string `json:"os"`
	OSVersion          string `json:"osVersion"`
}

// UpdateCountryDetailsRequest represents a request to update country details
type UpdateCountryDetailsRequest struct {
	UserId      string `json:"userId" validate:"required"`
	CountryCode string `json:"countryCode" validate:"required"`
	CountryName string `json:"countryName" validate:"required"`
}

// UpdateLastOpenedAtRequest represents a request to update last opened timestamp
type UpdateLastOpenedAtRequest struct {
	UserId       string `json:"userId" validate:"required"`
	LastOpenedAt int64  `json:"lastOpenedAt" validate:"required"`
}

// DeleteDeviceRequest represents a request to delete a device
type DeleteDeviceRequest struct {
	UserId string `json:"userId" validate:"required"`
}
