package services

import (
	"errors"
	"time"

	"github.com/moneymanager/moneymanager-backend/dto"
	"github.com/moneymanager/moneymanager-backend/models"
	"github.com/moneymanager/moneymanager-backend/stores"
	"github.com/moneymanager/moneymanager-backend/utils"
	log "github.com/sirupsen/logrus"
)

func DevicesPing() string {
	return "pong! from devices service"
}

// AddDevice creates a new device and stores it in Firestore
func AddDevice(req *dto.AddDeviceRequest) (*models.Device, error) {
	log.Debugf("AddDevice service called with request: %+v", req)

	// Generate ID if not provided
	deviceID := req.ID
	if deviceID == "" {
		deviceID = utils.GenerateId()
	}

	// Get current timestamp in milliseconds
	now := time.Now().UTC().UnixMilli()

	// Create device model
	device := &models.Device{
		ID:                 deviceID,
		PlatformType:       req.PlatformType,
		OS:                 req.OS,
		OSVersion:          req.OSVersion,
		CountryCode:        req.CountryCode,
		CountryName:        req.CountryName,
		CreatedAt:          now,
		UpdatedAt:          now,
		UserId:             req.UserId,
		LastOpenedAt:       now,
		AppVersion:         req.AppVersion,
		AppBuildNumber:     req.AppBuildNumber,
		DeviceManufacturer: req.DeviceManufacturer,
		LangCode:           req.LangCode,
		Timezone:           req.Timezone,
		TimezoneOffset:     req.TimezoneOffset,
		FCMToken:           req.FCMToken,
		Version:            1,
	}

	// Get device store instance
	deviceStore := stores.NewDeviceStore()

	// Save device
	err := deviceStore.SaveDevice(device)
	if err != nil {
		log.Errorf("Error saving device: %v", err)
		return nil, err
	}

	log.Infof("Device created successfully: %s", device.ID)
	return device, nil
}

// GetDevice retrieves a device by ID, verifying it belongs to the user
func GetDevice(deviceID string, userID string) (*models.Device, error) {
	log.Debugf("GetDevice service called with deviceID: %s, userID: %s", deviceID, userID)

	if deviceID == "" {
		return nil, errors.New("device ID cannot be empty")
	}
	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	deviceStore := stores.NewDeviceStore()

	// Retrieve the device
	device, err := deviceStore.GetDevice(deviceID)
	if err != nil {
		log.Errorf("Error retrieving device %s: %v", deviceID, err)
		return nil, err
	}

	// Verify device belongs to the user
	if device.UserId != userID {
		log.Warnf("Device %s does not belong to user %s", deviceID, userID)
		return nil, errors.New("device does not belong to this user")
	}

	log.Debugf("Device retrieved successfully: %s", deviceID)
	return device, nil
}

// UpdateDevice updates a device in Firestore
func UpdateDevice(deviceID string, req *dto.UpdateDeviceRequest) (*models.Device, error) {
	log.Debugf("UpdateDevice service called for device ID: %s with request: %+v", deviceID, req)

	if deviceID == "" {
		return nil, errors.New("device ID cannot be empty")
	}

	deviceStore := stores.NewDeviceStore()

	// Get existing device
	device, err := deviceStore.GetDevice(deviceID)
	if err != nil {
		log.Errorf("Error retrieving device: %v", err)
		return nil, err
	}

	// Update fields if provided
	if req.PlatformType != "" {
		device.PlatformType = req.PlatformType
	}
	if req.OS != "" {
		device.OS = req.OS
	}
	if req.OSVersion != "" {
		device.OSVersion = req.OSVersion
	}
	if req.CountryCode != "" {
		device.CountryCode = req.CountryCode
	}
	if req.CountryName != "" {
		device.CountryName = req.CountryName
	}
	if req.AppVersion != "" {
		device.AppVersion = req.AppVersion
	}
	if req.AppBuildNumber > 0 {
		device.AppBuildNumber = req.AppBuildNumber
	}
	if req.DeviceManufacturer != "" {
		device.DeviceManufacturer = req.DeviceManufacturer
	}
	if req.LangCode != "" {
		device.LangCode = req.LangCode
	}
	if req.Timezone != "" {
		device.Timezone = req.Timezone
	}
	if req.TimezoneOffset != 0 {
		device.TimezoneOffset = req.TimezoneOffset
	}
	if req.FCMToken != "" {
		device.FCMToken = req.FCMToken
	}

	// Update timestamps
	device.UpdatedAt = time.Now().UTC().UnixMilli()
	device.Version++

	// Save updated device
	err = deviceStore.UpdateDevice(device)
	if err != nil {
		log.Errorf("Error updating device: %v", err)
		return nil, err
	}

	log.Infof("Device updated successfully: %s", device.ID)
	return device, nil
}

// DeleteDevice deletes a device from Firestore
func DeleteDevice(deviceID string) error {
	log.Debugf("DeleteDevice service called for device ID: %s", deviceID)

	if deviceID == "" {
		return errors.New("device ID cannot be empty")
	}

	deviceStore := stores.NewDeviceStore()

	err := deviceStore.DeleteDevice(deviceID)
	if err != nil {
		log.Errorf("Error deleting device: %v", err)
		return err
	}

	log.Infof("Device deleted successfully: %s", deviceID)
	return nil
}

// UpdateVersionAndBuildNumber updates app version and build number
func UpdateVersionAndBuildNumber(deviceID string, req *dto.UpdateVersionBuildRequest) (*models.Device, error) {
	log.Debugf("UpdateVersionAndBuildNumber service called for device ID: %s", deviceID)

	if deviceID == "" {
		return nil, errors.New("device ID cannot be empty")
	}

	deviceStore := stores.NewDeviceStore()

	device, err := deviceStore.UpdateDeviceAppVersion(deviceID, req.AppVersion, req.AppBuildNumber)
	if err != nil {
		log.Errorf("Error updating device version and build number: %v", err)
		return nil, err
	}

	log.Infof("Device version and build number updated successfully: %s", device.ID)
	return device, nil
}

// UpdateFCMToken updates the FCM token of a device
func UpdateFCMToken(deviceID string, req *dto.UpdateFCMTokenRequest) (*models.Device, error) {
	log.Debugf("UpdateFCMToken service called for device ID: %s", deviceID)

	if deviceID == "" {
		return nil, errors.New("device ID cannot be empty")
	}

	deviceStore := stores.NewDeviceStore()

	device, err := deviceStore.UpdateDeviceFCMToken(deviceID, req.FCMToken)
	if err != nil {
		log.Errorf("Error updating device FCM token: %v", err)
		return nil, err
	}

	log.Infof("Device FCM token updated successfully: %s", device.ID)
	return device, nil
}

// UpdateLangCode updates the language code of a device
func UpdateLangCode(deviceID string, req *dto.UpdateLangCodeRequest) (*models.Device, error) {
	log.Debugf("UpdateLangCode service called for device ID: %s", deviceID)

	if deviceID == "" {
		return nil, errors.New("device ID cannot be empty")
	}

	deviceStore := stores.NewDeviceStore()

	device, err := deviceStore.UpdateDeviceLangCode(deviceID, req.LangCode)
	if err != nil {
		log.Errorf("Error updating device language code: %v", err)
		return nil, err
	}

	log.Infof("Device language code updated successfully: %s", device.ID)
	return device, nil
}

// UpdateDeviceDetails updates device details (manufacturer, platformType, os, osVersion)
func UpdateDeviceDetails(deviceID string, req *dto.UpdateDeviceDetailsRequest) (*models.Device, error) {
	log.Debugf("UpdateDeviceDetails service called for device ID: %s", deviceID)

	if deviceID == "" {
		return nil, errors.New("device ID cannot be empty")
	}

	deviceStore := stores.NewDeviceStore()

	device, err := deviceStore.UpdateDeviceDetails(deviceID, req.DeviceManufacturer, req.PlatformType, req.OS, req.OSVersion)
	if err != nil {
		log.Errorf("Error updating device details: %v", err)
		return nil, err
	}

	log.Infof("Device details updated successfully: %s", device.ID)
	return device, nil
}

// UpdateCountryDetails updates country code and country name
func UpdateCountryDetails(deviceID string, req *dto.UpdateCountryDetailsRequest) (*models.Device, error) {
	log.Debugf("UpdateCountryDetails service called for device ID: %s", deviceID)

	if deviceID == "" {
		return nil, errors.New("device ID cannot be empty")
	}

	deviceStore := stores.NewDeviceStore()

	device, err := deviceStore.UpdateDeviceCountryDetails(deviceID, req.CountryCode, req.CountryName)
	if err != nil {
		log.Errorf("Error updating device country details: %v", err)
		return nil, err
	}

	log.Infof("Device country details updated successfully: %s", device.ID)
	return device, nil
}

// UpdateLastOpenedAt updates the last opened timestamp
func UpdateLastOpenedAt(deviceID string, req *dto.UpdateLastOpenedAtRequest) (*models.Device, error) {
	log.Debugf("UpdateLastOpenedAt service called for device ID: %s", deviceID)

	if deviceID == "" {
		return nil, errors.New("device ID cannot be empty")
	}

	deviceStore := stores.NewDeviceStore()

	device, err := deviceStore.UpdateDeviceLastOpenedAt(deviceID, req.LastOpenedAt)
	if err != nil {
		log.Errorf("Error updating device last opened at: %v", err)
		return nil, err
	}

	log.Infof("Device last opened at updated successfully: %s", device.ID)
	return device, nil
}
