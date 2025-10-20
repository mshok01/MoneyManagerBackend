package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/moneymanager/moneymanager-backend/dto"
	"github.com/moneymanager/moneymanager-backend/services"
	log "github.com/sirupsen/logrus"
)

func UsersPing(c echo.Context) error {
	log.Debugf("UsersPing handler called")
	response := services.UsersPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}

// CreateUser handles POST request to create a new user
func CreateUser(c echo.Context) error {
	log.Debugf("CreateUser handler called")

	// Parse request body
	req := new(dto.CreateUserRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate mandatory fields
	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name is required"})
	}
	if req.CurrencyCode == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CurrencyCode is required"})
	}
	if req.FirebaseUID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "FirebaseUID is required"})
	}

	// Call service to create user
	user, err := services.CreateUser(req)
	if err != nil {
		log.Errorf("Error creating user: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create user"})
	}

	log.Infof("User created successfully: %s", user.ID)
	return c.JSON(http.StatusCreated, user)
}

// GetUser handles GET request to retrieve a user
func GetUser(c echo.Context) error {
	log.Debugf("GetUser handler called")

	userID := c.Param("id")
	if userID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	// Call service to get user
	user, err := services.GetUser(userID)
	if err != nil {
		log.Errorf("Error retrieving user: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve user"})
	}

	log.Infof("User retrieved successfully: %s", userID)
	return c.JSON(http.StatusOK, user)
}

// UpdateUser handles PUT request to update an entire user
func UpdateUser(c echo.Context) error {
	log.Debugf("UpdateUser handler called")

	userID := c.Param("id")
	if userID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	// Parse request body
	req := new(dto.UpdateUserRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Call service to update user
	user, err := services.UpdateUser(userID, req)
	if err != nil {
		log.Errorf("Error updating user: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update user"})
	}

	log.Infof("User updated successfully: %s", userID)
	return c.JSON(http.StatusOK, user)
}

// DeleteUser handles DELETE request to delete a user
func DeleteUser(c echo.Context) error {
	log.Debugf("DeleteUser handler called")

	userID := c.Param("id")
	if userID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	// Call service to delete user
	err := services.DeleteUser(userID)
	if err != nil {
		log.Errorf("Error deleting user: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete user"})
	}

	log.Infof("User deleted successfully: %s", userID)
	return c.JSON(http.StatusOK, map[string]string{"message": "User deleted successfully"})
}

// UpdateUserName handles PATCH request to update user name
func UpdateUserName(c echo.Context) error {
	log.Debugf("UpdateUserName handler called")

	userID := c.Param("id")
	if userID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	// Parse request body
	req := new(dto.UpdateUserNameRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate mandatory field
	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name is required"})
	}

	// Call service to update user name
	user, err := services.UpdateUserName(userID, req)
	if err != nil {
		log.Errorf("Error updating user name: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update user name"})
	}

	log.Infof("User name updated successfully: %s", userID)
	return c.JSON(http.StatusOK, user)
}

// UpdateUserEmail handles PATCH request to update user email
func UpdateUserEmail(c echo.Context) error {
	log.Debugf("UpdateUserEmail handler called")

	userID := c.Param("id")
	if userID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	// Parse request body
	req := new(dto.UpdateUserEmailRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate mandatory field
	if req.Email == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Email is required"})
	}

	// Call service to update user email
	user, err := services.UpdateUserEmail(userID, req)
	if err != nil {
		log.Errorf("Error updating user email: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update user email"})
	}

	log.Infof("User email updated successfully: %s", userID)
	return c.JSON(http.StatusOK, user)
}

// UpdateUserProfilePic handles PATCH request to update user profile picture
func UpdateUserProfilePic(c echo.Context) error {
	log.Debugf("UpdateUserProfilePic handler called")

	userID := c.Param("id")
	if userID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	// Parse request body
	req := new(dto.UpdateUserProfilePicRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Call service to update user profile picture
	user, err := services.UpdateUserProfilePic(userID, req)
	if err != nil {
		log.Errorf("Error updating user profile picture: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update user profile picture"})
	}

	log.Infof("User profile picture updated successfully: %s", userID)
	return c.JSON(http.StatusOK, user)
}

// UpdateUserCurrency handles PATCH request to update user currency
func UpdateUserCurrency(c echo.Context) error {
	log.Debugf("UpdateUserCurrency handler called")

	userID := c.Param("id")
	if userID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	// Parse request body
	req := new(dto.UpdateUserCurrencyRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate mandatory field
	if req.CurrencyCode == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CurrencyCode is required"})
	}

	// Call service to update user currency
	user, err := services.UpdateUserCurrency(userID, req)
	if err != nil {
		log.Errorf("Error updating user currency: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update user currency"})
	}

	log.Infof("User currency updated successfully: %s", userID)
	return c.JSON(http.StatusOK, user)
}

// UpdateUserFirebaseUID handles PATCH request to update user Firebase UID
func UpdateUserFirebaseUID(c echo.Context) error {
	log.Debugf("UpdateUserFirebaseUID handler called")

	userID := c.Param("id")
	if userID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	// Parse request body
	req := new(dto.UpdateUserFirebaseUIDRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate mandatory field
	if req.FirebaseUID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "FirebaseUID is required"})
	}

	// Call service to update user Firebase UID
	user, err := services.UpdateUserFirebaseUID(userID, req)
	if err != nil {
		log.Errorf("Error updating user Firebase UID: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update user Firebase UID"})
	}

	log.Infof("User Firebase UID updated successfully: %s", userID)
	return c.JSON(http.StatusOK, user)
}
