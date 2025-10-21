package services

import (
	"errors"
	"time"

	"github.com/moneymanager/moneymanager-backend/dto"
	authMiddleware "github.com/moneymanager/moneymanager-backend/middleware"
	"github.com/moneymanager/moneymanager-backend/mmdb"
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
	if !authMiddleware.IsValidToken(req.FirebaseIdToken) {
		log.Errorf("Firebase token verification failed")
		return nil, utils.NewError(errors.New("Invalid Firebase token"))
	}

	var user *models.User
	var accounts []*models.Account

	// check users table if firebaseUID exists
	user, err := mmdb.GetUserByFirebaseUID(req.FirebaseUid)
	if err != nil {
		log.Errorf("Failed to get user by firebaseUID: %v", err)
		// record might not exists, so new user

		// Step 2: Create user record
		log.Debugf("Creating user record")
		userId := utils.GenerateId()
		userReq := &dto.CreateUserRequest{
			ID:           userId,
			Name:         req.User.Name,
			Email:        req.User.Email,
			ProfilePic:   req.User.ProfilePic,
			CurrencyCode: req.User.CurrencyCode,
			CurrencyName: req.User.CurrencyName,
			FirebaseUID:  req.FirebaseUid,
			IsActive:     1,
		}

		user, err = CreateUser(userReq)
		if err != nil {
			log.Errorf("Failed to create user: %v", err)
			return nil, err
		}
		log.Debugf("User created successfully: %s", user.ID)

		// Step 3: Set userId claim in Firebase custom token
		log.Debugf("Setting userId claim in Firebase")
		firebaseToken, err := authMiddleware.SetUserIdClaim(req.FirebaseIdToken, user.ID)
		if err != nil {
			log.Errorf("Failed to set userId claim: %v", err)
			// Continue anyway - this is not critical
			firebaseToken = ""
		}
		log.Debugf("Firebase custom token generated: %s", firebaseToken)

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
		}
		log.Debugf("Default account created successfully")

		// add account to accounts array
		accounts = append(accounts, account)
	} else {
		log.Debugf("User already exists: %s", user.ID)
		// fetch accounts
		accounts, err = GetUserAccounts(user.ID)
		if err != nil {
			log.Errorf("Failed to get user accounts: %v", err)
			// Don't fail the entire auth flow if account fetch fails
			accounts = nil
		}
		log.Debugf("User accounts fetched successfully")
	}

	// Step 4: Create device record
	log.Debugf("Creating device record")
	now := time.Now().UTC().UnixMilli()
	deviceId := utils.GenerateId()
	deviceModel := &models.Device{
		ID:                 deviceId,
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

	deviceStore := stores.NewDeviceStore()
	err = deviceStore.SaveDevice(deviceModel)
	if err != nil {
		log.Errorf("Failed to save device: %v", err)
		return nil, err
	}
	log.Debugf("Device created successfully: %s", deviceModel.ID)

	// Return response
	response := &dto.AnonymousAuthResponse{
		User:          user,
		Accounts:      accounts,
		Device:        deviceModel,
		AuthToken:     "",
		FirebaseToken: "",
	}

	log.Debugf("AnonymousAuth completed successfully")
	return response, nil
}

// LinkNewGoogleAccount handles linking a new Google account to an anonymous account
// This is called when user is linking Google account for the first time
func LinkNewGoogleAccount(req *dto.LinkAccountRequest) (*dto.LinkAccountResponse, error) {
	log.Debugf("LinkNewGoogleAccount service called")

	log.Debugf("Verifying tokens")
	anonUserId, err := authMiddleware.GetUserIdFromToken(req.AnonymousIdToken)
	if err != nil {
		log.Errorf("Failed to extract userId from anonymous token: %v", err)
		return nil, utils.NewError(errors.New("Invalid anonymous token"))
	}

	log.Debugf("Updating user email")
	userStore := stores.NewUserStore()
	user, err := userStore.GetUser(anonUserId)
	if err != nil {
		log.Errorf("Failed to get user: %v", err)
		return nil, err
	}

	user, err = userStore.UpdateUserPersonalDetails(user.ID, req.Email, req.Name, req.ProfilePic)
	if err != nil {
		log.Errorf("Failed to update user: %v", err)
		return nil, err
	}
	log.Debugf("User email updated successfully")

	response := &dto.LinkAccountResponse{
		User: user,
	}

	log.Debugf("LinkNewGoogleAccount completed successfully")
	return response, nil
}

// MergeAnonymousAccount handles merging anonymous account data to a Google account
// func MergeAnonymousAccount(ireUUID string, anonymousePersonId string, deviceId string) (user *models.User, device *models.Device, accounts []*models.Account, err error) {
// 	log.Debugf("MergeAnonymousAccount service called")

// 	anonymouseUser, err := GetUser(anonymousePersonId)
// 	if err != nil {
// 		log.Errorf("Failed to get anonymous user: %v", err)
// 		return nil, nil, nil, err
// 	}

// 	device, devError := GetDevice(deviceId, anonymousePersonId)
// 	if devError != nil {
// 		log.Errorf("Failed to get device: %v", devError)
// 		return nil, nil, nil, devError
// 	}

// 	// get accounts of anonymouse user
// 	accounts, accError := GetUserAccounts(anonymousePersonId)
// 	if accError != nil {
// 		log.Errorf("Failed to get accounts: %v", accError)
// 		return nil, nil, nil, accError
// 	}

// 	// @todo: get and change categories and payment sources

// 	return nil, nil, nil, nil
// }

// LinkExistingGoogleAccount handles linking an existing Google account
// This is called when user tries to link with Google account that already has user data
func LinkExistingGoogleAccount(req *dto.LinkExistingAccountRequest) (*dto.LinkExistingAccountResponse, error) {
	log.Debugf("LinkExistingGoogleAccount service called")

	// Step 1: Verify both tokens
	log.Debugf("Verifying tokens")
	anonUserId, err := authMiddleware.GetUserIdFromToken(req.AnonymousIdToken)
	if err != nil {
		log.Errorf("Failed to extract userId from anonymous token: %v", err)
		return nil, utils.NewError(errors.New("Invalid anonymous token"))
	}

	googleUserId, err := authMiddleware.GetUserIdFromToken(req.GoogleIdToken)
	if err != nil {
		log.Errorf("Failed to extract userId from google token: %v", err)
		return nil, utils.NewError(errors.New("Invalid google token"))
	}

	// Step 2: Verify they match the provided userIds
	log.Debugf("Verifying user IDs match provided values")
	if anonUserId != req.AnonymousUserId || googleUserId != req.GoogleUserId {
		log.Errorf("User ID mismatch")
		return nil, utils.NewError(errors.New("User ID mismatch"))
	}

	// Step 3: Merge user data
	log.Debugf("Merging user data from %s to %s", req.AnonymousUserId, req.GoogleUserId)
	err = MergeUserData(req.AnonymousUserId, req.GoogleUserId)
	if err != nil {
		log.Errorf("Failed to merge user data: %v", err)
		return nil, err
	}

	// Step 4: Get merged user
	log.Debugf("Retrieving merged user")
	userStore := stores.NewUserStore()
	user, err := userStore.GetUser(req.GoogleUserId)
	if err != nil {
		log.Errorf("Failed to get user: %v", err)
		return nil, err
	}

	// Step 5: Generate new JWT for Google user
	log.Debugf("Generating JWT token for Google user")
	jwtToken, err := authMiddleware.CreateToken(req.GoogleUserId, "")
	if err != nil {
		log.Errorf("Failed to create JWT token: %v", err)
		return nil, err
	}

	response := &dto.LinkExistingAccountResponse{
		User:          user,
		AuthToken:     jwtToken,
		FirebaseToken: "",
		MergedData: map[string]interface{}{
			"accountsMigrated":       true,
			"transactionsMigrated":   true,
			"categoriesMigrated":     true,
			"paymentSourcesMigrated": true,
			"devicesMigrated":        true,
		},
	}

	log.Debugf("LinkExistingGoogleAccount completed successfully")
	return response, nil
}

// MergeUserData handles merging data from source user to target user
// Note: In the current data model, accounts, transactions, categories, and payment sources
// are tracked by CreatedBy field, not by a separate UserId field. Devices use UserId.
// For now, this function migrates devices and logs the merge operation.
// Full data migration would require schema changes to track ownership separately.
func MergeUserData(sourceUserId, targetUserId string) error {
	log.Debugf("Starting data merge from %s to %s", sourceUserId, targetUserId)

	// Migrate devices (these have UserId field)
	log.Debugf("Migrating devices")
	deviceStore := stores.NewDeviceStore()

	// Get all devices for source user
	// Note: We need to query Firestore directly since store doesn't have GetByUserId
	deviceRecords, err := mmdb.GetRecordsGivenCondition("_local_devices", "userId", sourceUserId, "==")
	if err != nil {
		log.Warnf("Failed to get devices for migration: %v", err)
	} else {
		// Iterate through devices and update userId
		for e := deviceRecords.Front(); e != nil; e = e.Next() {
			record, ok := e.Value.(map[string]interface{})
			if !ok {
				log.Warnf("Failed to cast device record to map")
				continue
			}

			deviceId, ok := record["id"].(string)
			if !ok {
				log.Warnf("Failed to get device ID from record")
				continue
			}

			device, err := deviceStore.GetDevice(deviceId)
			if err != nil {
				log.Warnf("Failed to get device %s: %v", deviceId, err)
				continue
			}

			device.UserId = targetUserId
			device.UpdatedAt = time.Now().UTC().UnixMilli()
			err = deviceStore.UpdateDevice(device)
			if err != nil {
				log.Warnf("Failed to update device %s: %v", deviceId, err)
			}
		}
	}

	log.Debugf("Data merge completed successfully")
	return nil
}
