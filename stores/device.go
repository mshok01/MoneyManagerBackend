package stores

import (
	"errors"
	"sync"
	"time"

	"github.com/moneymanager/moneymanager-backend/conf"
	"github.com/moneymanager/moneymanager-backend/mmdb"
	"github.com/moneymanager/moneymanager-backend/models"
	log "github.com/sirupsen/logrus"
)

// DeviceStore handles all storage and retrieval operations for devices
// with per-device locking to ensure only one operation happens at a time
type DeviceStore struct {
	globalMutex sync.RWMutex
	deviceLocks map[string]*sync.Mutex
}

// NewDeviceStore creates a new instance of DeviceStore
func NewDeviceStore() *DeviceStore {
	return &DeviceStore{
		deviceLocks: make(map[string]*sync.Mutex),
	}
}

// getDeviceLock returns the lock for a specific device ID, creating one if it doesn't exist
func (ds *DeviceStore) getDeviceLock(deviceID string) *sync.Mutex {
	ds.globalMutex.Lock()
	defer ds.globalMutex.Unlock()

	if lock, exists := ds.deviceLocks[deviceID]; exists {
		return lock
	}

	newLock := &sync.Mutex{}
	ds.deviceLocks[deviceID] = newLock
	return newLock
}

// withLockedDevice is a helper method that handles locking, getting, modifying, and saving a device
func (ds *DeviceStore) withLockedDevice(deviceID string, operationName string, fn func(*models.Device) error) (*models.Device, error) {
	if deviceID == "" {
		return nil, errors.New("device ID cannot be empty")
	}
	if operationName == "" {
		return nil, errors.New("operation name cannot be empty")
	}
	if fn == nil {
		return nil, errors.New("operation function cannot be nil")
	}

	lock := ds.getDeviceLock(deviceID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Starting operation '%s' for device ID: %s", operationName, deviceID)

	device := &models.Device{}
	err := mmdb.Get(conf.TABLE_DEVICES, deviceID, device)
	if err != nil {
		log.Errorf("Error retrieving device %s: %v", deviceID, err)
		return nil, err
	}

	err = fn(device)
	if err != nil {
		log.Errorf("Error applying operation '%s' to device %s: %v", operationName, deviceID, err)
		return nil, err
	}

	device.UpdatedAt = time.Now().UTC().UnixMilli()
	device.Version++

	err = mmdb.Save(conf.TABLE_DEVICES, deviceID, device)
	if err != nil {
		log.Errorf("Error saving device %s after operation '%s': %v", deviceID, operationName, err)
		return nil, err
	}

	log.Infof("Operation '%s' completed successfully for device %s", operationName, deviceID)
	return device, nil
}

// SaveDevice saves a device to Firestore with locking
func (ds *DeviceStore) SaveDevice(device *models.Device) error {
	if device == nil {
		return errors.New("device cannot be nil")
	}
	if device.ID == "" {
		return errors.New("device ID cannot be empty")
	}

	lock := ds.getDeviceLock(device.ID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Saving device with ID: %s", device.ID)

	// Initialize version to 1 for new devices
	device.Version = 1

	// Set timestamps if not already set
	now := time.Now().UTC().UnixMilli()
	if device.CreatedAt == 0 {
		device.CreatedAt = now
	}
	if device.UpdatedAt == 0 {
		device.UpdatedAt = now
	}

	err := mmdb.Save(conf.TABLE_DEVICES, device.ID, device)
	if err != nil {
		log.Errorf("Error saving device %s to Firestore: %v", device.ID, err)
		return err
	}

	log.Infof("Device %s saved successfully", device.ID)
	return nil
}

// GetDevice retrieves a device from Firestore with locking
func (ds *DeviceStore) GetDevice(deviceID string) (*models.Device, error) {
	if deviceID == "" {
		return nil, errors.New("device ID cannot be empty")
	}

	lock := ds.getDeviceLock(deviceID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Retrieving device with ID: %s", deviceID)

	device := &models.Device{}
	err := mmdb.Get(conf.TABLE_DEVICES, deviceID, device)
	if err != nil {
		log.Errorf("Error retrieving device %s from Firestore: %v", deviceID, err)
		return nil, err
	}

	log.Debugf("Device %s retrieved successfully", deviceID)
	return device, nil
}

// UpdateDevice updates a device in Firestore with locking
func (ds *DeviceStore) UpdateDevice(device *models.Device) error {
	if device == nil {
		return errors.New("device cannot be nil")
	}
	if device.ID == "" {
		return errors.New("device ID cannot be empty")
	}

	lock := ds.getDeviceLock(device.ID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Updating device with ID: %s", device.ID)

	err := mmdb.UpdateByID(conf.TABLE_DEVICES, device.ID, device)
	if err != nil {
		log.Errorf("Error updating device %s in Firestore: %v", device.ID, err)
		return err
	}

	log.Infof("Device %s updated successfully", device.ID)
	return nil
}

// DeleteDevice deletes a device from Firestore with locking
func (ds *DeviceStore) DeleteDevice(deviceID string) error {
	if deviceID == "" {
		return errors.New("device ID cannot be empty")
	}

	lock := ds.getDeviceLock(deviceID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Deleting device with ID: %s", deviceID)

	err := mmdb.DeleteByID(conf.TABLE_DEVICES, deviceID)
	if err != nil {
		log.Errorf("Error deleting device %s from Firestore: %v", deviceID, err)
		return err
	}

	log.Infof("Device %s deleted successfully", deviceID)
	return nil
}

// ExistsDevice checks if a device exists with locking
func (ds *DeviceStore) ExistsDevice(deviceID string) bool {
	if deviceID == "" {
		return false
	}

	lock := ds.getDeviceLock(deviceID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Checking if device exists: %s", deviceID)

	exists := mmdb.Exists(conf.TABLE_DEVICES, deviceID)
	log.Debugf("Device %s exists: %v", deviceID, exists)
	return exists
}

// UpdateDeviceFCMToken updates only the FCM token field of a device
func (ds *DeviceStore) UpdateDeviceFCMToken(deviceID string, fcmToken string) (*models.Device, error) {
	return ds.withLockedDevice(deviceID, "UpdateDeviceFCMToken", func(device *models.Device) error {
		device.FCMToken = fcmToken
		return nil
	})
}

// UpdateDeviceLastOpenedAt updates only the lastOpenedAt field of a device
func (ds *DeviceStore) UpdateDeviceLastOpenedAt(deviceID string, lastOpenedAt int64) (*models.Device, error) {
	return ds.withLockedDevice(deviceID, "UpdateDeviceLastOpenedAt", func(device *models.Device) error {
		device.LastOpenedAt = lastOpenedAt
		return nil
	})
}

// UpdateDeviceAppVersion updates only the app version fields of a device
func (ds *DeviceStore) UpdateDeviceAppVersion(deviceID string, appVersion string, appBuildNumber int) (*models.Device, error) {
	if appVersion == "" {
		return nil, errors.New("app version cannot be empty")
	}

	return ds.withLockedDevice(deviceID, "UpdateDeviceAppVersion", func(device *models.Device) error {
		device.AppVersion = appVersion
		device.AppBuildNumber = appBuildNumber
		return nil
	})
}

// UpdateDeviceLangCode updates only the language code field of a device
func (ds *DeviceStore) UpdateDeviceLangCode(deviceID string, langCode string) (*models.Device, error) {
	if langCode == "" {
		return nil, errors.New("language code cannot be empty")
	}

	return ds.withLockedDevice(deviceID, "UpdateDeviceLangCode", func(device *models.Device) error {
		device.LangCode = langCode
		return nil
	})
}

// UpdateDeviceCountryDetails updates country code and country name fields of a device
func (ds *DeviceStore) UpdateDeviceCountryDetails(deviceID string, countryCode string, countryName string) (*models.Device, error) {
	if countryCode == "" {
		return nil, errors.New("country code cannot be empty")
	}
	if countryName == "" {
		return nil, errors.New("country name cannot be empty")
	}

	return ds.withLockedDevice(deviceID, "UpdateDeviceCountryDetails", func(device *models.Device) error {
		device.CountryCode = countryCode
		device.CountryName = countryName
		return nil
	})
}

// UpdateDeviceDetails updates device details (manufacturer, platformType, os, osVersion)
func (ds *DeviceStore) UpdateDeviceDetails(deviceID string, manufacturer string, platformType string, os string, osVersion string) (*models.Device, error) {
	return ds.withLockedDevice(deviceID, "UpdateDeviceDetails", func(device *models.Device) error {
		if manufacturer != "" {
			device.DeviceManufacturer = manufacturer
		}
		if platformType != "" {
			device.PlatformType = platformType
		}
		if os != "" {
			device.OS = os
		}
		if osVersion != "" {
			device.OSVersion = osVersion
		}
		return nil
	})
}
