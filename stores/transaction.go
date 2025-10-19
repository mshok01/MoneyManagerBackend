package stores

import (
	"errors"
	"sync"
	"time"

	"github.com/moneymanager/moneymanager-backend/conf"
	"github.com/moneymanager/moneymanager-backend/glibdb"
	"github.com/moneymanager/moneymanager-backend/models"
	log "github.com/sirupsen/logrus"
)

// TransactionStore handles all storage and retrieval operations for transactions
// with per-transaction locking to ensure only one operation happens at a time
type TransactionStore struct {
	globalMutex      sync.RWMutex
	transactionLocks map[string]*sync.Mutex
}

// NewTransactionStore creates a new instance of TransactionStore
func NewTransactionStore() *TransactionStore {
	return &TransactionStore{
		transactionLocks: make(map[string]*sync.Mutex),
	}
}

// getTransactionLock returns the lock for a specific transaction ID, creating one if it doesn't exist
func (ts *TransactionStore) getTransactionLock(transactionID string) *sync.Mutex {
	ts.globalMutex.Lock()
	defer ts.globalMutex.Unlock()

	if lock, exists := ts.transactionLocks[transactionID]; exists {
		return lock
	}

	newLock := &sync.Mutex{}
	ts.transactionLocks[transactionID] = newLock
	return newLock
}

// withLockedTransaction is a helper method that handles locking, getting, modifying, and saving a transaction
func (ts *TransactionStore) withLockedTransaction(transactionID string, operationName string, fn func(*models.Transaction) error) (*models.Transaction, error) {
	if transactionID == "" {
		return nil, errors.New("transaction ID cannot be empty")
	}
	if operationName == "" {
		return nil, errors.New("operation name cannot be empty")
	}
	if fn == nil {
		return nil, errors.New("operation function cannot be nil")
	}

	lock := ts.getTransactionLock(transactionID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Starting operation '%s' for transaction ID: %s", operationName, transactionID)

	transaction := &models.Transaction{}
	err := glibdb.Get(conf.TABLE_TRANSACTIONS, transactionID, transaction)
	if err != nil {
		log.Errorf("Error retrieving transaction %s: %v", transactionID, err)
		return nil, err
	}

	err = fn(transaction)
	if err != nil {
		log.Errorf("Error applying operation '%s' to transaction %s: %v", operationName, transactionID, err)
		return nil, err
	}

	transaction.UpdatedAt = time.Now().UTC().UnixMilli()
	transaction.Version++

	err = glibdb.Save(conf.TABLE_TRANSACTIONS, transactionID, transaction)
	if err != nil {
		log.Errorf("Error saving transaction %s after operation '%s': %v", transactionID, operationName, err)
		return nil, err
	}

	log.Infof("Operation '%s' completed successfully for transaction %s", operationName, transactionID)
	return transaction, nil
}

// SaveTransaction saves a transaction to Firestore with locking
func (ts *TransactionStore) SaveTransaction(transaction *models.Transaction) error {
	if transaction == nil {
		return errors.New("transaction cannot be nil")
	}
	if transaction.ID == "" {
		return errors.New("transaction ID cannot be empty")
	}

	lock := ts.getTransactionLock(transaction.ID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Saving transaction with ID: %s", transaction.ID)

	// Initialize version to 1 for new transactions
	transaction.Version = 1

	// Set timestamps if not already set
	now := time.Now().UTC().UnixMilli()
	if transaction.CreatedAt == 0 {
		transaction.CreatedAt = now
	}
	if transaction.UpdatedAt == 0 {
		transaction.UpdatedAt = now
	}

	err := glibdb.Save(conf.TABLE_TRANSACTIONS, transaction.ID, transaction)
	if err != nil {
		log.Errorf("Error saving transaction %s to Firestore: %v", transaction.ID, err)
		return err
	}

	log.Infof("Transaction %s saved successfully", transaction.ID)
	return nil
}

// GetTransaction retrieves a transaction from Firestore with locking
func (ts *TransactionStore) GetTransaction(transactionID string) (*models.Transaction, error) {
	if transactionID == "" {
		return nil, errors.New("transaction ID cannot be empty")
	}

	lock := ts.getTransactionLock(transactionID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Retrieving transaction with ID: %s", transactionID)

	transaction := &models.Transaction{}
	err := glibdb.Get(conf.TABLE_TRANSACTIONS, transactionID, transaction)
	if err != nil {
		log.Errorf("Error retrieving transaction %s from Firestore: %v", transactionID, err)
		return nil, err
	}

	log.Debugf("Transaction %s retrieved successfully", transactionID)
	return transaction, nil
}

// UpdateTransaction updates a transaction in Firestore with locking
func (ts *TransactionStore) UpdateTransaction(transaction *models.Transaction) error {
	if transaction == nil {
		return errors.New("transaction cannot be nil")
	}
	if transaction.ID == "" {
		return errors.New("transaction ID cannot be empty")
	}

	lock := ts.getTransactionLock(transaction.ID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Updating transaction with ID: %s", transaction.ID)

	err := glibdb.UpdateByID(conf.TABLE_TRANSACTIONS, transaction.ID, transaction)
	if err != nil {
		log.Errorf("Error updating transaction %s in Firestore: %v", transaction.ID, err)
		return err
	}

	log.Infof("Transaction %s updated successfully", transaction.ID)
	return nil
}

// DeleteTransaction deletes a transaction from Firestore with locking
func (ts *TransactionStore) DeleteTransaction(transactionID string) error {
	if transactionID == "" {
		return errors.New("transaction ID cannot be empty")
	}

	lock := ts.getTransactionLock(transactionID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Deleting transaction with ID: %s", transactionID)

	err := glibdb.DeleteByID(conf.TABLE_TRANSACTIONS, transactionID)
	if err != nil {
		log.Errorf("Error deleting transaction %s from Firestore: %v", transactionID, err)
		return err
	}

	log.Infof("Transaction %s deleted successfully", transactionID)
	return nil
}

// ExistsTransaction checks if a transaction exists with locking
func (ts *TransactionStore) ExistsTransaction(transactionID string) bool {
	if transactionID == "" {
		return false
	}

	lock := ts.getTransactionLock(transactionID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Checking if transaction exists: %s", transactionID)

	exists := glibdb.Exists(conf.TABLE_TRANSACTIONS, transactionID)
	log.Debugf("Transaction %s exists: %v", transactionID, exists)
	return exists
}

// UpdateTransactionAmount updates only the amount field of a transaction
func (ts *TransactionStore) UpdateTransactionAmount(transactionID string, amount float64) (*models.Transaction, error) {
	if amount < 0 {
		return nil, errors.New("transaction amount cannot be negative")
	}

	return ts.withLockedTransaction(transactionID, "UpdateTransactionAmount", func(transaction *models.Transaction) error {
		transaction.Amount = amount
		return nil
	})
}

// UpdateTransactionDescription updates only the description field of a transaction
func (ts *TransactionStore) UpdateTransactionDescription(transactionID string, description string) (*models.Transaction, error) {
	return ts.withLockedTransaction(transactionID, "UpdateTransactionDescription", func(transaction *models.Transaction) error {
		transaction.Description = description
		return nil
	})
}

// UpdateTransactionIsActive updates only the isActive field of a transaction
func (ts *TransactionStore) UpdateTransactionIsActive(transactionID string, isActive int) (*models.Transaction, error) {
	if isActive < 0 || isActive > 2 {
		return nil, errors.New("isActive must be 0, 1, or 2")
	}

	return ts.withLockedTransaction(transactionID, "UpdateTransactionIsActive", func(transaction *models.Transaction) error {
		transaction.IsActive = isActive
		return nil
	})
}

// UpdateTransactionCategoryID updates only the categoryId field of a transaction
func (ts *TransactionStore) UpdateTransactionCategoryID(transactionID string, categoryID string) (*models.Transaction, error) {
	if categoryID == "" {
		return nil, errors.New("category ID cannot be empty")
	}

	return ts.withLockedTransaction(transactionID, "UpdateTransactionCategoryID", func(transaction *models.Transaction) error {
		transaction.CategoryID = categoryID
		return nil
	})
}

// UpdateTransactionPaymentSourceID updates only the paymentSourceId field of a transaction
func (ts *TransactionStore) UpdateTransactionPaymentSourceID(transactionID string, paymentSourceID string) (*models.Transaction, error) {
	if paymentSourceID == "" {
		return nil, errors.New("payment source ID cannot be empty")
	}

	return ts.withLockedTransaction(transactionID, "UpdateTransactionPaymentSourceID", func(transaction *models.Transaction) error {
		transaction.PaymentSourceID = paymentSourceID
		return nil
	})
}

// UpdateTransactionTransactionDate updates only the transactionDate field of a transaction
func (ts *TransactionStore) UpdateTransactionTransactionDate(transactionID string, transactionDate int64) (*models.Transaction, error) {
	return ts.withLockedTransaction(transactionID, "UpdateTransactionTransactionDate", func(transaction *models.Transaction) error {
		transaction.TransactionDate = transactionDate
		return nil
	})
}
