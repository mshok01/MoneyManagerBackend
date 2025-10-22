package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/moneymanager/moneymanager-backend/dto"
	"github.com/moneymanager/moneymanager-backend/services"
	log "github.com/sirupsen/logrus"
)

func PaymentSourcesPing(c echo.Context) error {
	log.Debugf("PaymentSourcesPing handler called")
	response := services.PaymentSourcesPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}

// GetDefaultPaymentSources handles GET request to retrieve default payment sources
func GetDefaultPaymentSources(c echo.Context) error {
	log.Debugf("GetDefaultPaymentSources handler called")

	// Call service to get default payment sources
	paymentSources, err := services.GetDefaultPaymentSources()
	if err != nil {
		log.Errorf("Error retrieving default payment sources: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve default payment sources"})
	}

	log.Infof("Default payment sources retrieved successfully, count: %d", len(paymentSources))
	return c.JSON(http.StatusOK, paymentSources)
}

// GetUserPaymentSources handles GET request to retrieve user's payment sources
func GetUserPaymentSources(c echo.Context) error {
	log.Debugf("GetUserPaymentSources handler called")

	// Get user ID from context (set by JWT middleware)
	userID, ok := c.Get("UserId").(string)
	if !ok || userID == "" {
		log.Errorf("User ID not found in context")
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	// Call service to get payment sources
	paymentSources, err := services.GetUserPaymentSources(userID)
	if err != nil {
		log.Errorf("Error retrieving payment sources: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve payment sources"})
	}

	log.Infof("Payment sources retrieved successfully for user %s, count: %d", userID, len(paymentSources))
	return c.JSON(http.StatusOK, paymentSources)
}

// CreatePaymentSource handles POST request to create a new payment source
func CreatePaymentSource(c echo.Context) error {
	log.Debugf("CreatePaymentSource handler called")

	// Parse request body
	req := new(dto.PaymentSourceCreateRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate required fields
	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name is required"})
	}

	// Call service to create payment source
	paymentSource, err := services.CreatePaymentSource(req)
	if err != nil {
		log.Errorf("Error creating payment source: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	log.Infof("Payment source created successfully with ID: %s", paymentSource.ID)
	return c.JSON(http.StatusCreated, paymentSource)
}

// BulkCreatePaymentSources handles POST request to bulk create payment sources
func BulkCreatePaymentSources(c echo.Context) error {
	log.Debugf("BulkCreatePaymentSources handler called")

	// Parse request body
	req := new(dto.BulkCreatePaymentSourcesRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate request
	if len(req.PaymentSources) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "PaymentSources array cannot be empty"})
	}

	// Call service to bulk create payment sources
	response, err := services.BulkCreatePaymentSources(req)
	if err != nil {
		log.Errorf("Error bulk creating payment sources: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to bulk create payment sources"})
	}

	log.Infof("Bulk create payment sources completed: %d created, %d failed", response.CreatedCount, response.FailedCount)
	return c.JSON(http.StatusCreated, response)
}

// DeletePaymentSource handles DELETE request to delete a payment source
func DeletePaymentSource(c echo.Context) error {
	log.Debugf("DeletePaymentSource handler called")

	paymentSourceID := c.Param("id")
	if paymentSourceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Payment source ID is required"})
	}

	// Parse request body
	req := new(dto.DeletePaymentSourceRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate required fields
	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "UserID is required"})
	}

	// Call service to delete payment source
	paymentSource, err := services.DeletePaymentSource(paymentSourceID, req.UserID)
	if err != nil {
		log.Errorf("Error deleting payment source: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	log.Infof("Payment source %s deleted successfully", paymentSourceID)
	return c.JSON(http.StatusOK, paymentSource)
}

// UpdatePaymentSourceName handles PATCH request to update payment source name
func UpdatePaymentSourceName(c echo.Context) error {
	log.Debugf("UpdatePaymentSourceName handler called")

	paymentSourceID := c.Param("id")
	if paymentSourceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Payment source ID is required"})
	}

	// Parse request body
	req := new(dto.UpdatePaymentSourceNameRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate required fields
	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "UserID is required"})
	}
	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name is required"})
	}

	// Call service to update payment source name
	paymentSource, err := services.UpdatePaymentSourceName(paymentSourceID, req.UserID, req.Name)
	if err != nil {
		log.Errorf("Error updating payment source name: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	log.Infof("Payment source %s name updated successfully", paymentSourceID)
	return c.JSON(http.StatusOK, paymentSource)
}

// UpdatePaymentSourceDescription handles PATCH request to update payment source description
func UpdatePaymentSourceDescription(c echo.Context) error {
	log.Debugf("UpdatePaymentSourceDescription handler called")

	paymentSourceID := c.Param("id")
	if paymentSourceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Payment source ID is required"})
	}

	// Parse request body
	req := new(dto.UpdatePaymentSourceDescriptionRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate required fields
	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "UserID is required"})
	}

	// Call service to update payment source description
	paymentSource, err := services.UpdatePaymentSourceDescription(paymentSourceID, req.UserID, req.Description)
	if err != nil {
		log.Errorf("Error updating payment source description: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	log.Infof("Payment source %s description updated successfully", paymentSourceID)
	return c.JSON(http.StatusOK, paymentSource)
}

// UpdatePaymentSourceIcon handles PATCH request to update payment source icon
func UpdatePaymentSourceIcon(c echo.Context) error {
	log.Debugf("UpdatePaymentSourceIcon handler called")

	paymentSourceID := c.Param("id")
	if paymentSourceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Payment source ID is required"})
	}

	// Parse request body
	req := new(dto.UpdatePaymentSourceIconRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate required fields
	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "UserID is required"})
	}

	// Call service to update payment source icon
	paymentSource, err := services.UpdatePaymentSourceIcon(paymentSourceID, req.UserID, req.Icon)
	if err != nil {
		log.Errorf("Error updating payment source icon: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	log.Infof("Payment source %s icon updated successfully", paymentSourceID)
	return c.JSON(http.StatusOK, paymentSource)
}

// UpdatePaymentSourceColor handles PATCH request to update payment source color
func UpdatePaymentSourceColor(c echo.Context) error {
	log.Debugf("UpdatePaymentSourceColor handler called")

	paymentSourceID := c.Param("id")
	if paymentSourceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Payment source ID is required"})
	}

	// Parse request body
	req := new(dto.UpdatePaymentSourceColorRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate required fields
	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "UserID is required"})
	}

	// Call service to update payment source color
	paymentSource, err := services.UpdatePaymentSourceColor(paymentSourceID, req.UserID, req.Color)
	if err != nil {
		log.Errorf("Error updating payment source color: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	log.Infof("Payment source %s color updated successfully", paymentSourceID)
	return c.JSON(http.StatusOK, paymentSource)
}

// UpdatePaymentSourceAccessTo handles PATCH request to update payment source accessTo
func UpdatePaymentSourceAccessTo(c echo.Context) error {
	log.Debugf("UpdatePaymentSourceAccessTo handler called")

	paymentSourceID := c.Param("id")
	if paymentSourceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Payment source ID is required"})
	}

	// Parse request body
	req := new(dto.UpdatePaymentSourceAccessToRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate required fields
	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "UserID is required"})
	}

	// Call service to update payment source accessTo
	paymentSource, err := services.UpdatePaymentSourceAccessTo(paymentSourceID, req.UserID, req.AccessTo)
	if err != nil {
		log.Errorf("Error updating payment source accessTo: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	log.Infof("Payment source %s accessTo updated successfully", paymentSourceID)
	return c.JSON(http.StatusOK, paymentSource)
}

// UpdatePaymentSource handles PUT request to update all payment source fields
func UpdatePaymentSource(c echo.Context) error {
	log.Debugf("UpdatePaymentSource handler called")

	paymentSourceID := c.Param("id")
	if paymentSourceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Payment source ID is required"})
	}

	// Parse request body
	req := new(dto.UpdatePaymentSourceRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate required fields
	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "UserID is required"})
	}

	// Call service to update payment source
	paymentSource, err := services.UpdatePaymentSource(paymentSourceID, req.UserID, req)
	if err != nil {
		log.Errorf("Error updating payment source: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	log.Infof("Payment source %s updated successfully", paymentSourceID)
	return c.JSON(http.StatusOK, paymentSource)
}
