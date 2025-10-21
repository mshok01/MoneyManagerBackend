package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	log "github.com/sirupsen/logrus"

	"github.com/moneymanager/moneymanager-backend/dto"
	auth "github.com/moneymanager/moneymanager-backend/middleware"
	"github.com/moneymanager/moneymanager-backend/services"
)

// SetUserId godoc
// @Summary Get detail of person
// @Tags Persons
// @Produce json
// @Success 200 {object} dto.SetUserIdResponse
// @Router /persons/createperson [get]
// @Failure 401 {object} dto.UnauthorizedResponse "missing jwt token or jwt token expired"
// @Failure 400 {object} dto.ErrordResponse "device, idToken and person are required"
// @Failure 500 {object} dto.ErrordResponse "unable to SetPersonIdClaim or unable to save device"
// func SetUserId(c echo.Context) error {
// 	log.Info("SetPersonid")

// 	row := new(IdTokenData)
// 	if err := c.Bind(row); err != nil {
// 		return err
// 	}

// 	log.Debugf("row.AuthToken: %s", row.AuthToken)
// 	log.Debugf("row.Device.Id: %s", row.Device.Id)

// 	user, customId, err := services.SetUserId(row.AuthToken, &row.Person)
// 	if err != nil {
// 		log.Error(err)
// 		return c.JSON(http.StatusInternalServerError, err)
// 	}

// 	newDevice, err := services.CreateNewDevice(row.Device, person.Id)
// 	log.Debugf("newDevice %s", newDevice.Id)
// 	if err != nil {
// 		return c.JSON(http.StatusInternalServerError, err)
// 	}

// 	return c.JSON(http.StatusCreated, map[string]interface{}{
// 		"user":     user,
// 		"device":   newDevice,
// 		"customId": customId,
// 	})
// }

// func UpdateFireIdAndCreateDevice(c echo.Context) error {
// 	log.Debugf("UpdateFireIdAndCreateDevice")

// 	row := new(IdTokenDataNew)
// 	if err := c.Bind(row); err != nil {
// 		return err
// 	}

// 	accessToken := row.AccessToken
// 	if !services.IsValidApiToken(accessToken) {
// 		return c.JSON(http.StatusUnauthorized, "Invalid access token")
// 	}

// 	log.Debugf("row.AuthToken: %s", row.AuthToken)
// 	log.Debugf("row.Device.Id: %s", row.Device.Id)

// 	user, customId, err := services.UpdateFireUUid(row.UserId, row.FirebaseUUID, row.AuthToken)
// 	if err != nil {
// 		log.Error(err)
// 		return c.JSON(http.StatusInternalServerError, err)
// 	}

// 	newDevice, err := services.CreateNewDevice(row.Device, user.Id)
// 	log.Debugf("newDevice %s", newDevice.Id)
// 	if err != nil {
// 		return c.JSON(http.StatusInternalServerError, err)
// 	}

// 	return c.JSON(http.StatusCreated, map[string]interface{}{
// 		"user":     user,
// 		"device":   newDevice,
// 		"customId": customId,
// 	})

// }

// AnonymousAuth godoc
// @Summary Authenticate anonymously with Firebase and create user
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.AnonymousAuthRequest true "Anonymous auth request"
// @Success 201 {object} dto.AnonymousAuthResponse "User created and authenticated successfully"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 401 {object} map[string]string "Firebase token verification failed"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /auth/anonymous [post]
func AnonymousAuth(c echo.Context) error {
	log.Debugf("AnonymousAuth handler called")

	// Parse request
	req := new(dto.AnonymousAuthRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Failed to bind request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// Validate request
	if err := c.Validate(req); err != nil {
		log.Errorf("Request validation failed: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Validation failed: " + err.Error(),
		})
	}

	log.Debugf("AnonymousAuth request validated")

	// Call service
	response, err := services.AnonymousAuth(req)
	if err != nil {
		log.Errorf("AnonymousAuth service failed: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Authentication failed: " + err.Error(),
		})
	}

	log.Debugf("AnonymousAuth completed successfully")
	return c.JSON(http.StatusCreated, response)
}

// LinkNewGoogleAccount godoc
// @Summary Link a new Google account to an anonymous account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LinkAccountRequest true "Link account request"
// @Success 200 {object} dto.LinkAccountResponse "Account linked successfully"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 401 {object} map[string]string "Token verification failed"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /auth/link-account [post]
func LinkNewGoogleAccount(c echo.Context) error {
	log.Debugf("LinkNewGoogleAccount handler called")

	// Parse request
	req := new(dto.LinkAccountRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Failed to bind request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// Validate request
	if err := c.Validate(req); err != nil {
		log.Errorf("Request validation failed: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Validation failed: " + err.Error(),
		})
	}

	log.Debugf("LinkNewGoogleAccount request validated")

	// Call service
	response, err := services.LinkNewGoogleAccount(req)
	if err != nil {
		log.Errorf("LinkNewGoogleAccount service failed: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Account linking failed: " + err.Error(),
		})
	}

	log.Debugf("LinkNewGoogleAccount completed successfully")
	return c.JSON(http.StatusOK, response)
}

func RemoveUserDetailsFromFirebase(c echo.Context) error {
	log.Debugf("RemoveUserDetailsFromFirebase handler called")

	// get firebase uid from param
	firebaseUID := c.Param("firebaseUID")
	if firebaseUID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Firebase UID is required"})
	}

	// call delete user from auth middleware
	err := auth.DeleteUser(firebaseUID)
	if err != nil {
		log.Errorf("DeleteUser service failed: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to delete user: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "User details removed successfully"})
}

// MergeAnonymousAccount godoc
// func MergeAnonymousAccount(c echo.Context) error {
// 	log.Debugf("MergeAnonymousAccount handler called")

// 	// Parse request
// 	req := new(dto.MergeAnonymousAccountRequest)
// 	if err := c.Bind(req); err != nil {
// 		log.Errorf("Failed to bind request: %v", err)
// 		return c.JSON(http.StatusBadRequest, map[string]string{
// 			"error": "Invalid request body",
// 		})
// 	}

// 	// Validate request
// 	if err := c.Validate(req); err != nil {
// 		log.Errorf("Request validation failed: %v", err)
// 		return c.JSON(http.StatusBadRequest, map[string]string{
// 			"error": "Validation failed: " + err.Error(),
// 		})
// 	}

// 	log.Debugf("MergeAnonymousAccount request validated")
// }

// LinkExistingGoogleAccount godoc
// @Summary Link an existing Google account with data migration
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LinkExistingAccountRequest true "Link existing account request"
// @Success 200 {object} dto.LinkExistingAccountResponse "Account linked and data merged successfully"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 401 {object} map[string]string "Token verification failed"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /auth/link-existing-account [post]
func LinkExistingGoogleAccount(c echo.Context) error {
	log.Debugf("LinkExistingGoogleAccount handler called")

	// Parse request
	req := new(dto.LinkExistingAccountRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Failed to bind request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// Validate request
	if err := c.Validate(req); err != nil {
		log.Errorf("Request validation failed: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Validation failed: " + err.Error(),
		})
	}

	log.Debugf("LinkExistingGoogleAccount request validated")

	// Call service
	response, err := services.LinkExistingGoogleAccount(req)
	if err != nil {
		log.Errorf("LinkExistingGoogleAccount service failed: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Account linking failed: " + err.Error(),
		})
	}

	log.Debugf("LinkExistingGoogleAccount completed successfully")
	return c.JSON(http.StatusOK, response)
}

// AuthPing godoc
// @Summary Ping auth service
// @Tags Auth
// @Produce json
// @Success 200 {object} map[string]string
// @Router /auth/ping [get]
func AuthPing(c echo.Context) error {
	log.Debugf("AuthPing handler called")
	response := services.AuthPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}
