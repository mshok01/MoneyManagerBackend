package services

import (
	"errors"
	"time"

	"github.com/moneymanager/moneymanager-backend/dto"
	auth "github.com/moneymanager/moneymanager-backend/middleware"
	"github.com/moneymanager/moneymanager-backend/models"
	"github.com/moneymanager/moneymanager-backend/stores"
	"github.com/moneymanager/moneymanager-backend/utils"
	log "github.com/sirupsen/logrus"
)

// AuthPing returns a ping response
func AuthPing() string {
	return "pong! from auth service"
}

// AnonymousAuth handles anonymous authentication flow
// 1. Verifies Firebase ID token
// 2. Creates user record
// 3. Sets userId claim in Firebase
// 4. Creates device record
// 5. Creates default account
// 6. Returns JWT token and user details
func AnonymousAuth(req *dto.AnonymousAuthRequest) (*dto.AnonymousAuthResponse, error) {
	log.Debugf("AnonymousAuth service called")

	// Step 1: Verify Firebase ID token
	log.Debugf("Verifying Firebase ID token")
	if !auth.IsValidToken(req.FirebaseIdToken) {
		log.Errorf("Firebase token verification failed")
		return nil, utils.NewError(errors.New("Invalid Firebase token"))
	}

	// Step 2: Create user record
	log.Debugf("Creating user record")
	userReq := &dto.CreateUserRequest{
		ID:           req.User.ID,
		Name:         req.User.Name,
		Email:        req.User.Email,
		ProfilePic:   req.User.ProfilePic,
		CurrencyCode: req.User.CurrencyCode,
		CurrencyName: req.User.CurrencyName,
		FirebaseUID:  req.FirebaseUid,
		IsActive:     1,
	}

	user, err := CreateUser(userReq)
	if err != nil {
		log.Errorf("Failed to create user: %v", err)
		return nil, err
	}
	log.Debugf("User created successfully: %s", user.ID)

	// Step 3: Set userId claim in Firebase custom token
	log.Debugf("Setting userId claim in Firebase")
	firebaseToken, err := auth.SetPersonIdClaim(req.FirebaseIdToken, user.ID)
	if err != nil {
		log.Errorf("Failed to set userId claim: %v", err)
		// Continue anyway - this is not critical
		firebaseToken = ""
	}
	log.Debugf("Firebase custom token generated")

	// Step 4: Create device record
	log.Debugf("Creating device record")
	now := time.Now().UTC().UnixMilli()
	deviceModel := &models.Device{
		ID:                 req.Device.ID,
		PlatformType:       req.Device.PlatformType,
		OS:                 req.Device.OS,
		OSVersion:          req.Device.OSVersion,
		CountryCode:        req.Device.CountryCode,
		CountryName:        req.Device.CountryName,
		CreatedAt:          now,
		UpdatedAt:          now,
		UserId:             user.ID,
		LastOpenedAt:       now,
		AppVersion:         req.Device.AppVersion,
		AppBuildNumber:     req.Device.AppBuildNumber,
		DeviceManufacturer: req.Device.DeviceManufacturer,
		LangCode:           req.Device.LangCode,
		Timezone:           req.Device.Timezone,
		TimezoneOffset:     req.Device.TimezoneOffset,
		FCMToken:           req.FCMToken,
		Version:            1,
	}

	// Generate device ID if not provided
	if deviceModel.ID == "" {
		deviceModel.ID = utils.GenerateId()
	}

	deviceStore := stores.NewDeviceStore()
	err = deviceStore.SaveDevice(deviceModel)
	if err != nil {
		log.Errorf("Failed to save device: %v", err)
		return nil, err
	}
	log.Debugf("Device created successfully: %s", deviceModel.ID)

	// Step 5: Create default account
	log.Debugf("Creating default account")
	accountReq := &dto.AccountCreateRequest{
		Name:             "Main Account",
		Description:      "Your primary account for tracking expenses and income",
		BaseCurrency:     user.CurrencyCode,
		BaseCurrencyName: user.CurrencyName,
		AccountType:      0, // 0 for personal account
	}

	account, err := CreateAccount(accountReq, user.ID)
	if err != nil {
		log.Errorf("Failed to create default account: %v", err)
		// Don't fail the entire auth flow if account creation fails
		account = nil
	}
	log.Debugf("Default account created successfully")

	// Step 6: Create JWT token
	log.Debugf("Creating JWT token")
	jwtToken, err := auth.CreateToken(user.ID, deviceModel.ID)
	if err != nil {
		log.Errorf("Failed to create JWT token: %v", err)
		return nil, err
	}
	log.Debugf("JWT token created successfully")

	// Return response
	response := &dto.AnonymousAuthResponse{
		User:          user,
		Account:       account,
		Device:        deviceModel,
		AuthToken:     jwtToken,
		FirebaseToken: firebaseToken,
	}

	log.Debugf("AnonymousAuth completed successfully")
	return response, nil
}
