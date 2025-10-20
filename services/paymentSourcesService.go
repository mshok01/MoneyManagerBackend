package services

import (
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/moneymanager/moneymanager-backend/conf"
	"github.com/moneymanager/moneymanager-backend/dto"
	"github.com/moneymanager/moneymanager-backend/mmdb"
	"github.com/moneymanager/moneymanager-backend/models"
	"github.com/moneymanager/moneymanager-backend/stores"
	"github.com/moneymanager/moneymanager-backend/utils"
	log "github.com/sirupsen/logrus"
)

func PaymentSourcesPing() string {
	return "pong! from payment sources service"
}

// GetDefaultPaymentSources retrieves all default payment sources
func GetDefaultPaymentSources() ([]*models.PaymentSource, error) {
	log.Debugf("GetDefaultPaymentSources service called")

	// Query for payment sources where IsDefault = true and IsActive = 1
	criteria := []mmdb.Criterion{
		{Field: "IsDefault", Value: true, Operator: "=="},
		{Field: "IsActive", Value: 1, Operator: "=="},
	}

	rows, err := mmdb.GetByMultipleCriteria(conf.TABLE_PAYMENTSOURCES, criteria)
	if err != nil {
		log.Errorf("Error retrieving default payment sources: %v", err)
		return nil, err
	}

	// Convert list.List to []*models.PaymentSource
	var paymentSources []*models.PaymentSource
	for e := rows.Front(); e != nil; e = e.Next() {
		ps := &models.PaymentSource{}
		// Convert map to PaymentSource struct
		if data, ok := e.Value.(map[string]interface{}); ok {
			// Use JSON marshaling to convert map to struct
			jsonData, _ := json.Marshal(data)
			json.Unmarshal(jsonData, ps)
			paymentSources = append(paymentSources, ps)
		}
	}

	log.Debugf("Default payment sources retrieved successfully, count: %d", len(paymentSources))
	return paymentSources, nil
}

// GetUserPaymentSources retrieves all payment sources accessible to a user (user's payment sources + default payment sources)
func GetUserPaymentSources(userID string) ([]*models.PaymentSource, error) {
	log.Debugf("GetUserPaymentSources service called for userID: %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	// Query for all active payment sources
	rows, err := mmdb.GetRecordsGivenCondition(conf.TABLE_PAYMENTSOURCES, "IsActive", 1, "==")
	if err != nil {
		log.Errorf("Error retrieving payment sources: %v", err)
		return nil, err
	}

	// Convert list.List to []*models.PaymentSource and filter
	var userPaymentSources []*models.PaymentSource
	for e := rows.Front(); e != nil; e = e.Next() {
		ps := &models.PaymentSource{}
		// Convert map to PaymentSource struct
		if data, ok := e.Value.(map[string]interface{}); ok {
			// Use JSON marshaling to convert map to struct
			jsonData, _ := json.Marshal(data)
			json.Unmarshal(jsonData, ps)

			// Filter payment sources that are either:
			// 1. Default payment sources (IsDefault = true)
			// 2. Payment sources where user is in AccessTo list
			if ps.IsDefault || slices.Contains(ps.AccessTo, userID) {
				userPaymentSources = append(userPaymentSources, ps)
			}
		}
	}

	log.Debugf("Payment sources retrieved successfully for user %s, count: %d", userID, len(userPaymentSources))
	return userPaymentSources, nil
}

// CreatePaymentSource creates a new payment source and stores it in Firestore
func CreatePaymentSource(req *dto.PaymentSourceCreateRequest) (*models.PaymentSource, error) {
	log.Debugf("CreatePaymentSource service called with request: %+v", req)

	// Generate ID if not provided
	paymentSourceID := req.ID
	if paymentSourceID == "" {
		paymentSourceID = utils.GenerateId()
	}

	// Get current timestamp in milliseconds
	now := time.Now().UTC().UnixMilli()

	// Initialize AccessTo as empty slice if not provided
	accessTo := req.AccessTo
	if accessTo == nil {
		accessTo = []string{}
	}

	// Create payment source model
	paymentSource := &models.PaymentSource{
		ID:          paymentSourceID,
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
		Color:       req.Color,
		IsActive:    1,             // Default to active
		CreatedBy:   req.CreatedBy, // User ID creating this payment source (empty = default payment source)
		CreatedAt:   now,
		UpdatedAt:   now,
		AccessTo:    accessTo,
		IsDefault:   req.IsDefault,
	}

	// Save to Firestore using the store (which handles version initialization)
	paymentSourceStore := stores.NewPaymentSourceStore()
	err := paymentSourceStore.SavePaymentSource(paymentSource)
	if err != nil {
		log.Errorf("Error saving payment source to Firestore: %v", err)
		return nil, err
	}

	log.Infof("Payment source %s created successfully", paymentSourceID)
	return paymentSource, nil
}

// DeletePaymentSource marks a payment source as inactive if the user has access to it
func DeletePaymentSource(paymentSourceID string, userID string) (*models.PaymentSource, error) {
	log.Debugf("DeletePaymentSource service called with paymentSourceID: %s, userID: %s", paymentSourceID, userID)

	// Get the payment source store
	paymentSourceStore := stores.NewPaymentSourceStore()

	// Retrieve the payment source
	paymentSource, err := paymentSourceStore.GetPaymentSource(paymentSourceID)
	if err != nil {
		log.Errorf("Error retrieving payment source %s: %v", paymentSourceID, err)
		return nil, err
	}

	// Verify if user is in accessTo list
	if !slices.Contains(paymentSource.AccessTo, userID) {
		log.Warnf("User %s does not have access to payment source %s", userID, paymentSourceID)
		return nil, errors.New("user does not have access to this payment source")
	}

	// Mark as inactive
	paymentSource.IsActive = 0
	paymentSource.UpdatedAt = time.Now().UTC().UnixMilli()
	paymentSource.Version++

	err = paymentSourceStore.UpdatePaymentSource(paymentSource)
	if err != nil {
		log.Errorf("Error updating payment source %s: %v", paymentSourceID, err)
		return nil, err
	}

	log.Infof("Payment source %s deleted successfully", paymentSourceID)
	return paymentSource, nil
}

// UpdatePaymentSourceName updates only the name field of a payment source
func UpdatePaymentSourceName(paymentSourceID string, userID string, name string) (*models.PaymentSource, error) {
	log.Debugf("UpdatePaymentSourceName service called with paymentSourceID: %s, userID: %s, name: %s", paymentSourceID, userID, name)

	if name == "" {
		return nil, errors.New("payment source name cannot be empty")
	}

	// Get the payment source store
	paymentSourceStore := stores.NewPaymentSourceStore()

	// Retrieve the payment source
	paymentSource, err := paymentSourceStore.GetPaymentSource(paymentSourceID)
	if err != nil {
		log.Errorf("Error retrieving payment source %s: %v", paymentSourceID, err)
		return nil, err
	}

	// Verify if user is in accessTo list
	if !slices.Contains(paymentSource.AccessTo, userID) {
		log.Warnf("User %s does not have access to payment source %s", userID, paymentSourceID)
		return nil, errors.New("user does not have access to this payment source")
	}

	// Update using store method
	updatedPaymentSource, err := paymentSourceStore.UpdatePaymentSourceName(paymentSourceID, name)
	if err != nil {
		log.Errorf("Error updating payment source name: %v", err)
		return nil, err
	}

	log.Infof("Payment source %s name updated successfully", paymentSourceID)
	return updatedPaymentSource, nil
}

// UpdatePaymentSourceDescription updates only the description field of a payment source
func UpdatePaymentSourceDescription(paymentSourceID string, userID string, description string) (*models.PaymentSource, error) {
	log.Debugf("UpdatePaymentSourceDescription service called with paymentSourceID: %s, userID: %s", paymentSourceID, userID)

	// Get the payment source store
	paymentSourceStore := stores.NewPaymentSourceStore()

	// Retrieve the payment source
	paymentSource, err := paymentSourceStore.GetPaymentSource(paymentSourceID)
	if err != nil {
		log.Errorf("Error retrieving payment source %s: %v", paymentSourceID, err)
		return nil, err
	}

	// Verify if user is in accessTo list
	if !slices.Contains(paymentSource.AccessTo, userID) {
		log.Warnf("User %s does not have access to payment source %s", userID, paymentSourceID)
		return nil, errors.New("user does not have access to this payment source")
	}

	// Update using store method
	updatedPaymentSource, err := paymentSourceStore.UpdatePaymentSourceDescription(paymentSourceID, description)
	if err != nil {
		log.Errorf("Error updating payment source description: %v", err)
		return nil, err
	}

	log.Infof("Payment source %s description updated successfully", paymentSourceID)
	return updatedPaymentSource, nil
}

// UpdatePaymentSourceIcon updates only the icon field of a payment source
func UpdatePaymentSourceIcon(paymentSourceID string, userID string, icon string) (*models.PaymentSource, error) {
	log.Debugf("UpdatePaymentSourceIcon service called with paymentSourceID: %s, userID: %s", paymentSourceID, userID)

	// Get the payment source store
	paymentSourceStore := stores.NewPaymentSourceStore()

	// Retrieve the payment source
	paymentSource, err := paymentSourceStore.GetPaymentSource(paymentSourceID)
	if err != nil {
		log.Errorf("Error retrieving payment source %s: %v", paymentSourceID, err)
		return nil, err
	}

	// Verify if user is in accessTo list
	if !slices.Contains(paymentSource.AccessTo, userID) {
		log.Warnf("User %s does not have access to payment source %s", userID, paymentSourceID)
		return nil, errors.New("user does not have access to this payment source")
	}

	// Update using store method
	updatedPaymentSource, err := paymentSourceStore.UpdatePaymentSourceIcon(paymentSourceID, icon)
	if err != nil {
		log.Errorf("Error updating payment source icon: %v", err)
		return nil, err
	}

	log.Infof("Payment source %s icon updated successfully", paymentSourceID)
	return updatedPaymentSource, nil
}

// UpdatePaymentSourceColor updates only the color field of a payment source
func UpdatePaymentSourceColor(paymentSourceID string, userID string, color string) (*models.PaymentSource, error) {
	log.Debugf("UpdatePaymentSourceColor service called with paymentSourceID: %s, userID: %s", paymentSourceID, userID)

	// Get the payment source store
	paymentSourceStore := stores.NewPaymentSourceStore()

	// Retrieve the payment source
	paymentSource, err := paymentSourceStore.GetPaymentSource(paymentSourceID)
	if err != nil {
		log.Errorf("Error retrieving payment source %s: %v", paymentSourceID, err)
		return nil, err
	}

	// Verify if user is in accessTo list
	if !slices.Contains(paymentSource.AccessTo, userID) {
		log.Warnf("User %s does not have access to payment source %s", userID, paymentSourceID)
		return nil, errors.New("user does not have access to this payment source")
	}

	// Update using store method
	updatedPaymentSource, err := paymentSourceStore.UpdatePaymentSourceColor(paymentSourceID, color)
	if err != nil {
		log.Errorf("Error updating payment source color: %v", err)
		return nil, err
	}

	log.Infof("Payment source %s color updated successfully", paymentSourceID)
	return updatedPaymentSource, nil
}

// UpdatePaymentSourceAccessTo updates only the accessTo field of a payment source
func UpdatePaymentSourceAccessTo(paymentSourceID string, userID string, accessTo []string) (*models.PaymentSource, error) {
	log.Debugf("UpdatePaymentSourceAccessTo service called with paymentSourceID: %s, userID: %s", paymentSourceID, userID)

	// Get the payment source store
	paymentSourceStore := stores.NewPaymentSourceStore()

	// Retrieve the payment source
	paymentSource, err := paymentSourceStore.GetPaymentSource(paymentSourceID)
	if err != nil {
		log.Errorf("Error retrieving payment source %s: %v", paymentSourceID, err)
		return nil, err
	}

	// Verify if user is in accessTo list
	if !slices.Contains(paymentSource.AccessTo, userID) {
		log.Warnf("User %s does not have access to payment source %s", userID, paymentSourceID)
		return nil, errors.New("user does not have access to this payment source")
	}

	// Update using store method
	updatedPaymentSource, err := paymentSourceStore.UpdatePaymentSourceAccessTo(paymentSourceID, accessTo)
	if err != nil {
		log.Errorf("Error updating payment source accessTo: %v", err)
		return nil, err
	}

	log.Infof("Payment source %s accessTo updated successfully", paymentSourceID)
	return updatedPaymentSource, nil
}
