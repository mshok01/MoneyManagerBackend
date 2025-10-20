package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/moneymanager/moneymanager-backend/dto"
	"github.com/moneymanager/moneymanager-backend/services"
	log "github.com/sirupsen/logrus"
)

func DevicesPing(c echo.Context) error {
	log.Debugf("DevicesPing handler called")
	response := services.DevicesPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}

// GetDevice handles GET request to retrieve a device by ID
func GetDevice(c echo.Context) error {
	log.Debugf("GetDevice handler called")

	// Get user ID from context (set by JWT middleware)
	userID, ok := c.Get("userId").(string)
	if !ok || userID == "" {
		log.Errorf("User ID not found in context")
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	deviceID := c.Param("deviceId")
	if deviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Device ID is required"})
	}

	// Call service to get device
	device, err := services.GetDevice(deviceID, userID)
	if err != nil {
		log.Errorf("Error retrieving device: %v", err)
		if err.Error() == "device does not belong to this user" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve device"})
	}

	log.Infof("Device retrieved successfully: %s", deviceID)
	return c.JSON(http.StatusOK, device)
}

// AddDevice handles POST request to add a new device
func AddDevice(c echo.Context) error {
	log.Debugf("AddDevice handler called")

	// Parse request body
	req := new(dto.AddDeviceRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate mandatory fields: userId, fcmToken, appVersion, appBuildNumber
	if req.UserId == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "UserId is required"})
	}
	if req.FCMToken == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "FCMToken is required"})
	}
	if req.AppVersion == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "AppVersion is required"})
	}
	if req.AppBuildNumber == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "AppBuildNumber is required"})
	}

	// Call service to add device
	device, err := services.AddDevice(req)
	if err != nil {
		log.Errorf("Error adding device: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to add device"})
	}

	log.Infof("Device added successfully: %s", device.ID)
	return c.JSON(http.StatusCreated, device)
}

// UpdateDevice handles PUT request to update a device
func UpdateDevice(c echo.Context) error {
	log.Debugf("UpdateDevice handler called")

	// Get deviceId from URL parameter
	deviceID := c.Param("id")
	if deviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Device ID is required"})
	}

	// Parse request body
	req := new(dto.UpdateDeviceRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate userId
	if req.UserId == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	// Call service to update device
	device, err := services.UpdateDevice(deviceID, req)
	if err != nil {
		log.Errorf("Error updating device: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update device"})
	}

	log.Infof("Device updated successfully: %s", device.ID)
	return c.JSON(http.StatusOK, device)
}

// DeleteDevice handles DELETE request to delete a device
func DeleteDevice(c echo.Context) error {
	log.Debugf("DeleteDevice handler called")

	// Get deviceId from URL parameter
	deviceID := c.Param("id")
	if deviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Device ID is required"})
	}

	// Parse request body to get userId
	req := new(dto.DeleteDeviceRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate userId
	if req.UserId == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	// Call service to delete device
	err := services.DeleteDevice(deviceID)
	if err != nil {
		log.Errorf("Error deleting device: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete device"})
	}

	log.Infof("Device deleted successfully: %s", deviceID)
	return c.JSON(http.StatusOK, map[string]string{"message": "Device deleted successfully"})
}

// UpdateVersionAndBuildNumber handles PATCH request to update app version and build number
func UpdateVersionAndBuildNumber(c echo.Context) error {
	log.Debugf("UpdateVersionAndBuildNumber handler called")

	deviceID := c.Param("id")
	if deviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Device ID is required"})
	}

	req := new(dto.UpdateVersionBuildRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserId == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}
	if req.AppVersion == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "AppVersion is required"})
	}
	if req.AppBuildNumber == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "AppBuildNumber is required"})
	}

	device, err := services.UpdateVersionAndBuildNumber(deviceID, req)
	if err != nil {
		log.Errorf("Error updating device version and build number: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update device version and build number"})
	}

	log.Infof("Device version and build number updated successfully: %s", device.ID)
	return c.JSON(http.StatusOK, device)
}

// UpdateFCMToken handles PATCH request to update FCM token
func UpdateFCMToken(c echo.Context) error {
	log.Debugf("UpdateFCMToken handler called")

	deviceID := c.Param("id")
	if deviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Device ID is required"})
	}

	req := new(dto.UpdateFCMTokenRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserId == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}
	if req.FCMToken == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "FCMToken is required"})
	}

	device, err := services.UpdateFCMToken(deviceID, req)
	if err != nil {
		log.Errorf("Error updating device FCM token: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update device FCM token"})
	}

	log.Infof("Device FCM token updated successfully: %s", device.ID)
	return c.JSON(http.StatusOK, device)
}

// UpdateLangCode handles PATCH request to update language code
func UpdateLangCode(c echo.Context) error {
	log.Debugf("UpdateLangCode handler called")

	deviceID := c.Param("id")
	if deviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Device ID is required"})
	}

	req := new(dto.UpdateLangCodeRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserId == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}
	if req.LangCode == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "LangCode is required"})
	}

	device, err := services.UpdateLangCode(deviceID, req)
	if err != nil {
		log.Errorf("Error updating device language code: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update device language code"})
	}

	log.Infof("Device language code updated successfully: %s", device.ID)
	return c.JSON(http.StatusOK, device)
}

// UpdateDeviceDetails handles PATCH request to update device details
func UpdateDeviceDetails(c echo.Context) error {
	log.Debugf("UpdateDeviceDetails handler called")

	deviceID := c.Param("id")
	if deviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Device ID is required"})
	}

	req := new(dto.UpdateDeviceDetailsRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserId == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	device, err := services.UpdateDeviceDetails(deviceID, req)
	if err != nil {
		log.Errorf("Error updating device details: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update device details"})
	}

	log.Infof("Device details updated successfully: %s", device.ID)
	return c.JSON(http.StatusOK, device)
}

// UpdateCountryDetails handles PATCH request to update country details
func UpdateCountryDetails(c echo.Context) error {
	log.Debugf("UpdateCountryDetails handler called")

	deviceID := c.Param("id")
	if deviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Device ID is required"})
	}

	req := new(dto.UpdateCountryDetailsRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserId == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}
	if req.CountryCode == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CountryCode is required"})
	}
	if req.CountryName == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CountryName is required"})
	}

	device, err := services.UpdateCountryDetails(deviceID, req)
	if err != nil {
		log.Errorf("Error updating device country details: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update device country details"})
	}

	log.Infof("Device country details updated successfully: %s", device.ID)
	return c.JSON(http.StatusOK, device)
}

// UpdateLastOpenedAt handles PATCH request to update last opened timestamp
func UpdateLastOpenedAt(c echo.Context) error {
	log.Debugf("UpdateLastOpenedAt handler called")

	deviceID := c.Param("id")
	if deviceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Device ID is required"})
	}

	req := new(dto.UpdateLastOpenedAtRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserId == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}
	if req.LastOpenedAt == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "LastOpenedAt is required"})
	}

	device, err := services.UpdateLastOpenedAt(deviceID, req)
	if err != nil {
		log.Errorf("Error updating device last opened at: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update device last opened at"})
	}

	log.Infof("Device last opened at updated successfully: %s", device.ID)
	return c.JSON(http.StatusOK, device)
}
