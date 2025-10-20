package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/moneymanager/moneymanager-backend/dto"
	"github.com/moneymanager/moneymanager-backend/services"
	log "github.com/sirupsen/logrus"
)

func AccountsPing(c echo.Context) error {
	log.Debugf("AccountsPing handler called")
	response := services.AccountsPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}

// GetAccount handles GET request to retrieve an account by ID
func GetAccount(c echo.Context) error {
	log.Debugf("GetAccount handler called")

	// Get user ID from context (set by JWT middleware)
	userID, ok := c.Get("userId").(string)
	if !ok || userID == "" {
		log.Errorf("User ID not found in context")
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	accountID := c.Param("id")
	if accountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Account ID is required"})
	}

	// Call service to get account
	account, err := services.GetAccount(accountID, userID)
	if err != nil {
		log.Errorf("Error retrieving account: %v", err)
		if err.Error() == "user is not a member of this account" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve account"})
	}

	log.Infof("Account retrieved successfully: %s", accountID)
	return c.JSON(http.StatusOK, account)
}

// CreateAccount handles POST request to create a new account
func CreateAccount(c echo.Context) error {
	log.Debugf("CreateAccount handler called")

	// Get user ID from context
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		log.Errorf("User ID not found in context")
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	// Parse request body
	req := new(dto.AccountCreateRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate required fields
	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name is required"})
	}
	if req.BaseCurrency == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "BaseCurrency is required"})
	}
	if req.BaseCurrencyName == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "BaseCurrencyName is required"})
	}

	// Call service to create account
	account, err := services.CreateAccount(req, userID)
	if err != nil {
		log.Errorf("Error creating account: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create account"})
	}

	log.Infof("Account created successfully: %s", account.ID)
	return c.JSON(http.StatusCreated, account)
}

// UpdateAccount handles PUT request to update account general info
func UpdateAccount(c echo.Context) error {
	log.Debugf("UpdateAccount handler called")

	// Get user ID from context
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		log.Errorf("User ID not found in context")
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	accountID := c.Param("id")
	if accountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Account ID is required"})
	}

	req := new(dto.AccountUpdateRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	account, err := services.UpdateAccount(accountID, userID, req)
	if err != nil {
		log.Errorf("Error updating account: %v", err)
		if err.Error() == "user is not an admin of this account" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update account"})
	}

	log.Infof("Account updated successfully: %s", account.ID)
	return c.JSON(http.StatusOK, account)
}

// DeleteAccount handles DELETE request to delete an account
func DeleteAccount(c echo.Context) error {
	log.Debugf("DeleteAccount handler called")

	// Get user ID from context
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		log.Errorf("User ID not found in context")
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	accountID := c.Param("id")
	if accountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Account ID is required"})
	}

	err := services.DeleteAccount(accountID, userID)
	if err != nil {
		log.Errorf("Error deleting account: %v", err)
		if err.Error() == "only the account creator can delete the account" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete account"})
	}

	log.Infof("Account deleted successfully: %s", accountID)
	return c.JSON(http.StatusOK, map[string]string{"message": "Account deleted successfully"})
}

// UpdateAccountPic handles PATCH request to update account picture
func UpdateAccountPic(c echo.Context) error {
	log.Debugf("UpdateAccountPic handler called")

	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	accountID := c.Param("id")
	if accountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Account ID is required"})
	}

	req := new(dto.UpdateAccountPicRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.Pic == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Pic is required"})
	}

	account, err := services.UpdateAccountPic(accountID, userID, req.Pic)
	if err != nil {
		log.Errorf("Error updating account pic: %v", err)
		if err.Error() == "user is not an admin of this account" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update account pic"})
	}

	log.Infof("Account pic updated successfully: %s", account.ID)
	return c.JSON(http.StatusOK, account)
}

// UpdateAccountName handles PATCH request to update account name
func UpdateAccountName(c echo.Context) error {
	log.Debugf("UpdateAccountName handler called")

	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	accountID := c.Param("id")
	if accountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Account ID is required"})
	}

	req := new(dto.UpdateAccountNameRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name is required"})
	}

	account, err := services.UpdateAccountName(accountID, userID, req.Name)
	if err != nil {
		log.Errorf("Error updating account name: %v", err)
		if err.Error() == "user is not an admin of this account" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update account name"})
	}

	log.Infof("Account name updated successfully: %s", account.ID)
	return c.JSON(http.StatusOK, account)
}

// UpdateAccountDescription handles PATCH request to update account description
func UpdateAccountDescription(c echo.Context) error {
	log.Debugf("UpdateAccountDescription handler called")

	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	accountID := c.Param("id")
	if accountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Account ID is required"})
	}

	req := new(dto.UpdateAccountDescriptionRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	account, err := services.UpdateAccountDescription(accountID, userID, req.Description)
	if err != nil {
		log.Errorf("Error updating account description: %v", err)
		if err.Error() == "user is not an admin of this account" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update account description"})
	}

	log.Infof("Account description updated successfully: %s", account.ID)
	return c.JSON(http.StatusOK, account)
}

// AddMember handles POST request to add a member to an account
func AddMember(c echo.Context) error {
	log.Debugf("AddMember handler called")

	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	accountID := c.Param("id")
	if accountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Account ID is required"})
	}

	req := new(dto.AddMemberRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "UserID is required"})
	}

	account, err := services.AddMember(accountID, userID, req.UserID)
	if err != nil {
		log.Errorf("Error adding member: %v", err)
		if err.Error() == "user is not an admin of this account" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to add member"})
	}

	log.Infof("Member added successfully to account: %s", account.ID)
	return c.JSON(http.StatusOK, account)
}

// AddAdmin handles POST request to add an admin to an account
func AddAdmin(c echo.Context) error {
	log.Debugf("AddAdmin handler called")

	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	accountID := c.Param("id")
	if accountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Account ID is required"})
	}

	req := new(dto.AddAdminRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "UserID is required"})
	}

	account, err := services.AddAdmin(accountID, userID, req.UserID)
	if err != nil {
		log.Errorf("Error adding admin: %v", err)
		if err.Error() == "user is not an admin of this account" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to add admin"})
	}

	log.Infof("Admin added successfully to account: %s", account.ID)
	return c.JSON(http.StatusOK, account)
}

// RemoveMember handles DELETE request to remove a member from an account
func RemoveMember(c echo.Context) error {
	log.Debugf("RemoveMember handler called")

	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	accountID := c.Param("id")
	if accountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Account ID is required"})
	}

	memberID := c.Param("userId")
	if memberID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Member ID is required"})
	}

	account, err := services.RemoveMember(accountID, userID, memberID)
	if err != nil {
		log.Errorf("Error removing member: %v", err)
		if err.Error() == "user is not an admin of this account" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to remove member"})
	}

	log.Infof("Member removed successfully from account: %s", account.ID)
	return c.JSON(http.StatusOK, account)
}

// RemoveAdmin handles DELETE request to remove an admin from an account
func RemoveAdmin(c echo.Context) error {
	log.Debugf("RemoveAdmin handler called")

	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	accountID := c.Param("id")
	if accountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Account ID is required"})
	}

	adminID := c.Param("userId")
	if adminID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Admin ID is required"})
	}

	account, err := services.RemoveAdmin(accountID, userID, adminID)
	if err != nil {
		log.Errorf("Error removing admin: %v", err)
		if err.Error() == "user is not an admin of this account" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to remove admin"})
	}

	log.Infof("Admin removed successfully from account: %s", account.ID)
	return c.JSON(http.StatusOK, account)
}

// ExitAccount handles DELETE request for a member to exit an account
func ExitAccount(c echo.Context) error {
	log.Debugf("ExitAccount handler called")

	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	accountID := c.Param("id")
	if accountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Account ID is required"})
	}

	err := services.ExitAccount(accountID, userID)
	if err != nil {
		log.Errorf("Error exiting account: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to exit account"})
	}

	log.Infof("User exited account successfully: %s", accountID)
	return c.JSON(http.StatusOK, map[string]string{"message": "Successfully exited account"})
}

// UpdateAccountCurrency handles PATCH request to update account currency
func UpdateAccountCurrency(c echo.Context) error {
	log.Debugf("UpdateAccountCurrency handler called")

	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	accountID := c.Param("id")
	if accountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Account ID is required"})
	}

	req := new(dto.UpdateAccountCurrencyRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.BaseCurrency == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "BaseCurrency is required"})
	}
	if req.BaseCurrencyName == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "BaseCurrencyName is required"})
	}

	account, err := services.UpdateAccountCurrency(accountID, userID, req.BaseCurrency, req.BaseCurrencyName)
	if err != nil {
		log.Errorf("Error updating account currency: %v", err)
		if err.Error() == "user is not an admin of this account" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update account currency"})
	}

	log.Infof("Account currency updated successfully: %s", account.ID)
	return c.JSON(http.StatusOK, account)
}
