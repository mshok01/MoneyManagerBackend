package stores

import (
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/moneymanager/moneymanager-backend/conf"
	"github.com/moneymanager/moneymanager-backend/mmdb"
	"github.com/moneymanager/moneymanager-backend/models"
	log "github.com/sirupsen/logrus"
)

// AccountStore handles all storage and retrieval operations for accounts
// with per-account locking to ensure only one operation happens at a time
type AccountStore struct {
	globalMutex  sync.RWMutex
	accountLocks map[string]*sync.Mutex
}

// NewAccountStore creates a new instance of AccountStore
func NewAccountStore() *AccountStore {
	return &AccountStore{
		accountLocks: make(map[string]*sync.Mutex),
	}
}

// getAccountLock returns the lock for a specific account ID, creating one if it doesn't exist
func (as *AccountStore) getAccountLock(accountID string) *sync.Mutex {
	as.globalMutex.Lock()
	defer as.globalMutex.Unlock()

	if lock, exists := as.accountLocks[accountID]; exists {
		return lock
	}

	newLock := &sync.Mutex{}
	as.accountLocks[accountID] = newLock
	return newLock
}

// withLockedAccount is a helper method that handles locking, getting, modifying, and saving an account
func (as *AccountStore) withLockedAccount(accountID string, operationName string, fn func(*models.Account) error) (*models.Account, error) {
	if accountID == "" {
		return nil, errors.New("account ID cannot be empty")
	}
	if operationName == "" {
		return nil, errors.New("operation name cannot be empty")
	}
	if fn == nil {
		return nil, errors.New("operation function cannot be nil")
	}

	lock := as.getAccountLock(accountID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Starting operation '%s' for account ID: %s", operationName, accountID)

	account := &models.Account{}
	err := mmdb.Get(conf.TABLE_ACCOUNTS, accountID, account)
	if err != nil {
		log.Errorf("Error retrieving account %s: %v", accountID, err)
		return nil, err
	}

	err = fn(account)
	if err != nil {
		log.Errorf("Error applying operation '%s' to account %s: %v", operationName, accountID, err)
		return nil, err
	}

	account.UpdatedAt = time.Now().UTC().UnixMilli()
	account.Version++

	err = mmdb.Save(conf.TABLE_ACCOUNTS, accountID, account)
	if err != nil {
		log.Errorf("Error saving account %s after operation '%s': %v", accountID, operationName, err)
		return nil, err
	}

	log.Infof("Operation '%s' completed successfully for account %s", operationName, accountID)
	return account, nil
}

// SaveAccount saves an account to Firestore with locking
func (as *AccountStore) SaveAccount(account *models.Account) error {
	if account == nil {
		return errors.New("account cannot be nil")
	}
	if account.ID == "" {
		return errors.New("account ID cannot be empty")
	}

	lock := as.getAccountLock(account.ID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Saving account with ID: %s", account.ID)

	// Initialize version to 1 for new accounts
	account.Version = 1

	// Set timestamps if not already set
	now := time.Now().UTC().UnixMilli()
	if account.CreatedAt == 0 {
		account.CreatedAt = now
	}
	if account.UpdatedAt == 0 {
		account.UpdatedAt = now
	}

	err := mmdb.Save(conf.TABLE_ACCOUNTS, account.ID, account)
	if err != nil {
		log.Errorf("Error saving account %s to Firestore: %v", account.ID, err)
		return err
	}

	log.Infof("Account %s saved successfully", account.ID)
	return nil
}

// GetAccount retrieves an account from Firestore with locking
func (as *AccountStore) GetAccount(accountID string) (*models.Account, error) {
	if accountID == "" {
		return nil, errors.New("account ID cannot be empty")
	}

	lock := as.getAccountLock(accountID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Retrieving account with ID: %s", accountID)

	account := &models.Account{}
	err := mmdb.Get(conf.TABLE_ACCOUNTS, accountID, account)
	if err != nil {
		log.Errorf("Error retrieving account %s from Firestore: %v", accountID, err)
		return nil, err
	}

	log.Debugf("Account %s retrieved successfully", accountID)
	return account, nil
}

// UpdateAccount updates an account in Firestore with locking
func (as *AccountStore) UpdateAccount(account *models.Account) error {
	if account == nil {
		return errors.New("account cannot be nil")
	}
	if account.ID == "" {
		return errors.New("account ID cannot be empty")
	}

	lock := as.getAccountLock(account.ID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Updating account with ID: %s", account.ID)

	err := mmdb.UpdateByID(conf.TABLE_ACCOUNTS, account.ID, account)
	if err != nil {
		log.Errorf("Error updating account %s in Firestore: %v", account.ID, err)
		return err
	}

	log.Infof("Account %s updated successfully", account.ID)
	return nil
}

// DeleteAccount deletes an account from Firestore with locking
func (as *AccountStore) DeleteAccount(accountID string) error {
	if accountID == "" {
		return errors.New("account ID cannot be empty")
	}

	lock := as.getAccountLock(accountID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Deleting account with ID: %s", accountID)

	err := mmdb.DeleteByID(conf.TABLE_ACCOUNTS, accountID)
	if err != nil {
		log.Errorf("Error deleting account %s from Firestore: %v", accountID, err)
		return err
	}

	log.Infof("Account %s deleted successfully", accountID)
	return nil
}

// ExistsAccount checks if an account exists with locking
func (as *AccountStore) ExistsAccount(accountID string) bool {
	if accountID == "" {
		return false
	}

	lock := as.getAccountLock(accountID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Checking if account exists: %s", accountID)

	exists := mmdb.Exists(conf.TABLE_ACCOUNTS, accountID)
	log.Debugf("Account %s exists: %v", accountID, exists)
	return exists
}

// UpdateAccountName updates only the name field of an account
func (as *AccountStore) UpdateAccountName(accountID string, name string) (*models.Account, error) {
	if name == "" {
		return nil, errors.New("account name cannot be empty")
	}

	return as.withLockedAccount(accountID, "UpdateAccountName", func(account *models.Account) error {
		account.Name = name
		return nil
	})
}

// UpdateAccountDescription updates only the description field of an account
func (as *AccountStore) UpdateAccountDescription(accountID string, description string) (*models.Account, error) {
	return as.withLockedAccount(accountID, "UpdateAccountDescription", func(account *models.Account) error {
		account.Description = description
		return nil
	})
}

// UpdateAccountPic updates only the pic field of an account
func (as *AccountStore) UpdateAccountPic(accountID string, pic string) (*models.Account, error) {
	return as.withLockedAccount(accountID, "UpdateAccountPic", func(account *models.Account) error {
		account.Pic = pic
		return nil
	})
}

// UpdateAccountIsActive updates only the isActive field of an account
func (as *AccountStore) UpdateAccountIsActive(accountID string, isActive int) (*models.Account, error) {
	if isActive < 0 || isActive > 2 {
		return nil, errors.New("isActive must be 0, 1, or 2")
	}

	return as.withLockedAccount(accountID, "UpdateAccountIsActive", func(account *models.Account) error {
		account.IsActive = isActive
		return nil
	})
}

// UpdateAccountMembers updates only the members field of an account
func (as *AccountStore) UpdateAccountMembers(accountID string, members []string) (*models.Account, error) {
	return as.withLockedAccount(accountID, "UpdateAccountMembers", func(account *models.Account) error {
		account.Members = members
		return nil
	})
}

// UpdateAccountAdmins updates only the admins field of an account
func (as *AccountStore) UpdateAccountAdmins(accountID string, admins []string) (*models.Account, error) {
	return as.withLockedAccount(accountID, "UpdateAccountAdmins", func(account *models.Account) error {
		account.Admins = admins
		return nil
	})
}

// UpdateAccountBaseCurrency updates only the base currency fields of an account
func (as *AccountStore) UpdateAccountBaseCurrency(accountID string, baseCurrency string, baseCurrencyName string) (*models.Account, error) {
	if baseCurrency == "" {
		return nil, errors.New("base currency cannot be empty")
	}

	return as.withLockedAccount(accountID, "UpdateAccountBaseCurrency", func(account *models.Account) error {
		account.BaseCurrency = baseCurrency
		account.BaseCurrencyName = baseCurrencyName
		return nil
	})
}

// GetAccountsForUser retrieves all accounts for a user
func (as *AccountStore) GetAccountsForUser(userID string) ([]*models.Account, error) {
	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	// Query for all active accounts and filter by Members array
	rows, err := mmdb.GetRecordsGivenCondition(conf.TABLE_ACCOUNTS, "IsActive", 1, "==")
	if err != nil {
		log.Errorf("Error retrieving accounts: %v", err)
		return nil, err
	}

	// Convert list.List to []*models.Account and filter by Members array
	var accounts []*models.Account
	for e := rows.Front(); e != nil; e = e.Next() {
		account := &models.Account{}
		// Convert map to Account struct
		if data, ok := e.Value.(map[string]interface{}); ok {
			// Use JSON marshaling to convert map to struct
			jsonData, _ := json.Marshal(data)
			json.Unmarshal(jsonData, account)

			// Filter accounts where user is in Members array
			if slices.Contains(account.Members, userID) {
				accounts = append(accounts, account)
			}
		}
	}

	return accounts, nil
}
