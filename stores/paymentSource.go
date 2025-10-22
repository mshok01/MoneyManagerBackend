package stores

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/moneymanager/moneymanager-backend/conf"
	"github.com/moneymanager/moneymanager-backend/mmdb"
	"github.com/moneymanager/moneymanager-backend/models"
	log "github.com/sirupsen/logrus"
)

// PaymentSourceStore handles all storage and retrieval operations for payment sources
// with per-payment-source locking to ensure only one operation happens at a time
type PaymentSourceStore struct {
	globalMutex        sync.RWMutex
	paymentSourceLocks map[string]*sync.Mutex
}

// NewPaymentSourceStore creates a new instance of PaymentSourceStore
func NewPaymentSourceStore() *PaymentSourceStore {
	return &PaymentSourceStore{
		paymentSourceLocks: make(map[string]*sync.Mutex),
	}
}

// getPaymentSourceLock returns the lock for a specific payment source ID, creating one if it doesn't exist
func (pss *PaymentSourceStore) getPaymentSourceLock(paymentSourceID string) *sync.Mutex {
	pss.globalMutex.Lock()
	defer pss.globalMutex.Unlock()

	if lock, exists := pss.paymentSourceLocks[paymentSourceID]; exists {
		return lock
	}

	newLock := &sync.Mutex{}
	pss.paymentSourceLocks[paymentSourceID] = newLock
	return newLock
}

// withLockedPaymentSource is a helper method that handles locking, getting, modifying, and saving a payment source
func (pss *PaymentSourceStore) withLockedPaymentSource(paymentSourceID string, operationName string, fn func(*models.PaymentSource) error) (*models.PaymentSource, error) {
	if paymentSourceID == "" {
		return nil, errors.New("payment source ID cannot be empty")
	}
	if operationName == "" {
		return nil, errors.New("operation name cannot be empty")
	}
	if fn == nil {
		return nil, errors.New("operation function cannot be nil")
	}

	lock := pss.getPaymentSourceLock(paymentSourceID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Starting operation '%s' for payment source ID: %s", operationName, paymentSourceID)

	paymentSource := &models.PaymentSource{}
	err := mmdb.Get(conf.TABLE_PAYMENTSOURCES, paymentSourceID, paymentSource)
	if err != nil {
		log.Errorf("Error retrieving payment source %s: %v", paymentSourceID, err)
		return nil, err
	}

	err = fn(paymentSource)
	if err != nil {
		log.Errorf("Error applying operation '%s' to payment source %s: %v", operationName, paymentSourceID, err)
		return nil, err
	}

	paymentSource.UpdatedAt = time.Now().UTC().UnixMilli()
	paymentSource.Version++

	err = mmdb.Save(conf.TABLE_PAYMENTSOURCES, paymentSourceID, paymentSource)
	if err != nil {
		log.Errorf("Error saving payment source %s after operation '%s': %v", paymentSourceID, operationName, err)
		return nil, err
	}

	log.Infof("Operation '%s' completed successfully for payment source %s", operationName, paymentSourceID)
	return paymentSource, nil
}

// SavePaymentSource saves a payment source to Firestore with locking
func (pss *PaymentSourceStore) SavePaymentSource(paymentSource *models.PaymentSource) error {
	if paymentSource == nil {
		return errors.New("payment source cannot be nil")
	}
	if paymentSource.ID == "" {
		return errors.New("payment source ID cannot be empty")
	}

	lock := pss.getPaymentSourceLock(paymentSource.ID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Saving payment source with ID: %s", paymentSource.ID)

	// Initialize version to 1 for new payment sources
	paymentSource.Version = 1

	// Set timestamps if not already set
	now := time.Now().UTC().UnixMilli()
	if paymentSource.CreatedAt == 0 {
		paymentSource.CreatedAt = now
	}
	if paymentSource.UpdatedAt == 0 {
		paymentSource.UpdatedAt = now
	}

	err := mmdb.Save(conf.TABLE_PAYMENTSOURCES, paymentSource.ID, paymentSource)
	if err != nil {
		log.Errorf("Error saving payment source %s to Firestore: %v", paymentSource.ID, err)
		return err
	}

	log.Infof("Payment source %s saved successfully", paymentSource.ID)
	return nil
}

// GetPaymentSource retrieves a payment source from Firestore with locking
func (pss *PaymentSourceStore) GetPaymentSource(paymentSourceID string) (*models.PaymentSource, error) {
	if paymentSourceID == "" {
		return nil, errors.New("payment source ID cannot be empty")
	}

	lock := pss.getPaymentSourceLock(paymentSourceID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Retrieving payment source with ID: %s", paymentSourceID)

	paymentSource := &models.PaymentSource{}
	err := mmdb.Get(conf.TABLE_PAYMENTSOURCES, paymentSourceID, paymentSource)
	if err != nil {
		log.Errorf("Error retrieving payment source %s from Firestore: %v", paymentSourceID, err)
		return nil, err
	}

	log.Debugf("Payment source %s retrieved successfully", paymentSourceID)
	return paymentSource, nil
}

// UpdatePaymentSource updates a payment source in Firestore with locking
func (pss *PaymentSourceStore) UpdatePaymentSource(paymentSource *models.PaymentSource) error {
	if paymentSource == nil {
		return errors.New("payment source cannot be nil")
	}
	if paymentSource.ID == "" {
		return errors.New("payment source ID cannot be empty")
	}

	lock := pss.getPaymentSourceLock(paymentSource.ID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Updating payment source with ID: %s", paymentSource.ID)

	err := mmdb.UpdateByID(conf.TABLE_PAYMENTSOURCES, paymentSource.ID, paymentSource)
	if err != nil {
		log.Errorf("Error updating payment source %s in Firestore: %v", paymentSource.ID, err)
		return err
	}

	log.Infof("Payment source %s updated successfully", paymentSource.ID)
	return nil
}

// DeletePaymentSource deletes a payment source from Firestore with locking
func (pss *PaymentSourceStore) DeletePaymentSource(paymentSourceID string) error {
	if paymentSourceID == "" {
		return errors.New("payment source ID cannot be empty")
	}

	lock := pss.getPaymentSourceLock(paymentSourceID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Deleting payment source with ID: %s", paymentSourceID)

	err := mmdb.DeleteByID(conf.TABLE_PAYMENTSOURCES, paymentSourceID)
	if err != nil {
		log.Errorf("Error deleting payment source %s from Firestore: %v", paymentSourceID, err)
		return err
	}

	log.Infof("Payment source %s deleted successfully", paymentSourceID)
	return nil
}

// ExistsPaymentSource checks if a payment source exists with locking
func (pss *PaymentSourceStore) ExistsPaymentSource(paymentSourceID string) bool {
	if paymentSourceID == "" {
		return false
	}

	lock := pss.getPaymentSourceLock(paymentSourceID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Checking if payment source exists: %s", paymentSourceID)

	exists := mmdb.Exists(conf.TABLE_PAYMENTSOURCES, paymentSourceID)
	log.Debugf("Payment source %s exists: %v", paymentSourceID, exists)
	return exists
}

// UpdatePaymentSourceName updates only the name field of a payment source
func (pss *PaymentSourceStore) UpdatePaymentSourceName(paymentSourceID string, name string) (*models.PaymentSource, error) {
	if name == "" {
		return nil, errors.New("payment source name cannot be empty")
	}

	return pss.withLockedPaymentSource(paymentSourceID, "UpdatePaymentSourceName", func(ps *models.PaymentSource) error {
		ps.Name = name
		return nil
	})
}

// UpdatePaymentSourceDescription updates only the description field of a payment source
func (pss *PaymentSourceStore) UpdatePaymentSourceDescription(paymentSourceID string, description string) (*models.PaymentSource, error) {
	return pss.withLockedPaymentSource(paymentSourceID, "UpdatePaymentSourceDescription", func(ps *models.PaymentSource) error {
		ps.Description = description
		return nil
	})
}

// UpdatePaymentSourceIcon updates only the icon field of a payment source
func (pss *PaymentSourceStore) UpdatePaymentSourceIcon(paymentSourceID string, icon string) (*models.PaymentSource, error) {
	return pss.withLockedPaymentSource(paymentSourceID, "UpdatePaymentSourceIcon", func(ps *models.PaymentSource) error {
		ps.Icon = icon
		return nil
	})
}

// UpdatePaymentSourceColor updates only the color field of a payment source
func (pss *PaymentSourceStore) UpdatePaymentSourceColor(paymentSourceID string, color string) (*models.PaymentSource, error) {
	return pss.withLockedPaymentSource(paymentSourceID, "UpdatePaymentSourceColor", func(ps *models.PaymentSource) error {
		ps.Color = color
		return nil
	})
}

// UpdatePaymentSourceIsActive updates only the isActive field of a payment source
func (pss *PaymentSourceStore) UpdatePaymentSourceIsActive(paymentSourceID string, isActive int) (*models.PaymentSource, error) {
	if isActive < 0 || isActive > 2 {
		return nil, errors.New("isActive must be 0, 1, or 2")
	}

	return pss.withLockedPaymentSource(paymentSourceID, "UpdatePaymentSourceIsActive", func(ps *models.PaymentSource) error {
		ps.IsActive = isActive
		return nil
	})
}

// UpdatePaymentSourceIsDefault updates only the isDefault field of a payment source
func (pss *PaymentSourceStore) UpdatePaymentSourceIsDefault(paymentSourceID string, isDefault bool) (*models.PaymentSource, error) {
	return pss.withLockedPaymentSource(paymentSourceID, "UpdatePaymentSourceIsDefault", func(ps *models.PaymentSource) error {
		ps.IsDefault = isDefault
		return nil
	})
}

// UpdatePaymentSourceAccessTo updates only the accessTo field of a payment source
func (pss *PaymentSourceStore) UpdatePaymentSourceAccessTo(paymentSourceID string, accessTo []string) (*models.PaymentSource, error) {
	return pss.withLockedPaymentSource(paymentSourceID, "UpdatePaymentSourceAccessTo", func(ps *models.PaymentSource) error {
		ps.AccessTo = accessTo
		return nil
	})
}

// UpdatePaymentSourceFields updates multiple fields of a payment source at once
// Only updates fields that are provided (non-empty strings or non-nil slices)
func (pss *PaymentSourceStore) UpdatePaymentSourceFields(paymentSourceID string, name, description, icon, color string, accessTo []string) (*models.PaymentSource, error) {
	return pss.withLockedPaymentSource(paymentSourceID, "UpdatePaymentSourceFields", func(ps *models.PaymentSource) error {
		if name != "" {
			ps.Name = name
		}
		ps.Description = description
		ps.Icon = icon
		ps.Color = color
		if accessTo != nil {
			ps.AccessTo = accessTo
		}
		return nil
	})
}

// GetUserAccessiblePaymentSources retrieves payment sources accessible to a user using two optimized queries
// Query 1: All default active payment sources (IsDefault = true AND IsActive = 1)
// Query 2: All active payment sources where user is in AccessTo (AccessTo contains userId AND IsActive = 1)
// Returns merged results with duplicates removed
func (pss *PaymentSourceStore) GetUserAccessiblePaymentSources(userID string) ([]*models.PaymentSource, error) {
	log.Debugf("Retrieving accessible payment sources for user %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	// Query 1: Get all default active payment sources
	defaultCriteria := []mmdb.Criterion{
		{Field: "IsDefault", Value: true, Operator: "=="},
		{Field: "IsActive", Value: 1, Operator: "=="},
	}
	defaultRows, err := mmdb.GetByMultipleCriteria(conf.TABLE_PAYMENTSOURCES, defaultCriteria)
	if err != nil {
		log.Errorf("Error retrieving default payment sources: %v", err)
		return nil, err
	}

	// Query 2: Get all active payment sources where user is in AccessTo
	userRows, err := mmdb.GetRecordsGivenCondition(conf.TABLE_PAYMENTSOURCES, "AccessTo", userID, "array-contains")
	if err != nil {
		log.Errorf("Error retrieving user payment sources for %s: %v", userID, err)
		return nil, err
	}

	// Merge results and remove duplicates using a map
	paymentSourceMap := make(map[string]*models.PaymentSource)

	// Process default payment sources
	for e := defaultRows.Front(); e != nil; e = e.Next() {
		ps := &models.PaymentSource{}
		if data, ok := e.Value.(map[string]interface{}); ok {
			jsonData, _ := json.Marshal(data)
			json.Unmarshal(jsonData, ps)
			if ps.ID != "" {
				paymentSourceMap[ps.ID] = ps
			}
		}
	}

	// Process user payment sources (will overwrite duplicates, but they're the same)
	for e := userRows.Front(); e != nil; e = e.Next() {
		ps := &models.PaymentSource{}
		if data, ok := e.Value.(map[string]interface{}); ok {
			jsonData, _ := json.Marshal(data)
			json.Unmarshal(jsonData, ps)
			if ps.ID != "" && ps.IsActive == 1 {
				paymentSourceMap[ps.ID] = ps
			}
		}
	}

	// Convert map to slice
	paymentSources := make([]*models.PaymentSource, 0, len(paymentSourceMap))
	for _, ps := range paymentSourceMap {
		paymentSources = append(paymentSources, ps)
	}

	log.Debugf("Accessible payment sources for user %s retrieved successfully, count: %d", userID, len(paymentSources))
	return paymentSources, nil
}
