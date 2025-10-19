package models

type Device struct {
	ID                 string `json:"id"`
	PlatformType       string `json:"platformType"`
	OS                 string `json:"os"`
	OSVersion          string `json:"osVersion"`
	CountryCode        string `json:"countryCode"`
	CountryName        string `json:"countryName"`
	CreatedAt          int64  `json:"createdAt"`
	UpdatedAt          int64  `json:"updatedAt"`
	UserId             string `json:"userId"`
	LastOpenedAt       int64  `json:"lastOpenedAt"`
	AppVersion         string `json:"appVersion"`
	AppBuildNumber     int    `json:"appBuildNumber"`
	DeviceManufacturer string `json:"deviceManufacturer"`
	LangCode           string `json:"langCode"`
	Timezone           string `json:"timezone"`
	TimezoneOffset     int    `json:"timezoneOffset"`
	FCMToken           string `json:"fcmToken"`
	Version            int    `json:"version"`
}
